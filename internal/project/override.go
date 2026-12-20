package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/biairmal/ply/internal/standards"
)

// settings are the values that layers declare and overrides can set.
type settings struct {
	coverageMin int
	tools       map[string]string
	baselines   map[string]string // Taskfile variable to value
	tasks       []string          // the project's own, for `task verify`
}

func (o Override) target() string { return o.Set + o.Add + o.Merge + o.Replace }

func checkOverrides(overrides []Override) error {
	for i, o := range overrides {
		actions := 0
		for _, action := range []string{o.Set, o.Add, o.Merge, o.Replace} {
			if action != "" {
				actions++
			}
		}
		switch {
		case actions != 1:
			return fmt.Errorf("override %d: use exactly one of set, add, merge or replace", i+1)
		case strings.TrimSpace(o.Reason) == "":
			return fmt.Errorf("override %d (%s) needs a reason", i+1, o.target())
		case (o.Set != "") != (o.To != ""):
			return fmt.Errorf("override %d (%s): set and to go together", i+1, o.target())
		case (o.Merge != "") != (o.With != nil):
			return fmt.Errorf("override %d (%s): merge and with go together", i+1, o.target())
		}
	}
	return nil
}

// newSettings merges the layers' values, then applies the project's set and add overrides.
func newSettings(layers []standards.Layer, local fs.FS, overrides []Override) (settings, error) {
	s := settings{tools: map[string]string{}, baselines: map[string]string{}}
	for _, layer := range layers {
		maps.Copy(s.tools, layer.Tools)
		if layer.CoverageMin != 0 {
			s.coverageMin = layer.CoverageMin
		}
	}
	for _, o := range overrides {
		var err error
		switch {
		case o.Set != "":
			err = s.set(o.Set, o.To)
		case o.Add != "":
			err = s.add(o.Add, local)
		}
		if err != nil {
			return settings{}, err
		}
	}
	return s, nil
}

// safeBaseline keeps a baseline, which becomes a command argument, to a commit or a file path.
var safeBaseline = regexp.MustCompile(`^[A-Za-z0-9_.][A-Za-z0-9_./-]*$`)

func (s *settings) set(name, value string) error {
	tool, isTool := strings.CutPrefix(name, "tools.")
	switch {
	case name == "coverage_min":
		percent, err := strconv.Atoi(value)
		if err != nil || percent < 0 || percent > 100 {
			return fmt.Errorf("coverage_min is %q, want a whole number from 0 to 100", value)
		}
		s.coverageMin = percent
	case isTool && tool != "":
		s.tools[tool] = value
	case name == "sast_baseline" || name == "secrets_baseline":
		if !safeBaseline.MatchString(value) {
			return fmt.Errorf("%s is %q, want a commit or a file path", name, value)
		}
		s.baselines[strings.ToUpper(name)] = value
	default:
		return fmt.Errorf("unknown setting %q (available: coverage_min, tools.<name>, sast_baseline, secrets_baseline)", name)
	}
	return nil
}

func (s *settings) add(task string, local fs.FS) error {
	data, err := fs.ReadFile(local, "Taskfile.yml")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	var taskfile struct {
		Tasks map[string]any `yaml:"tasks"`
	}
	if err := yaml.Unmarshal(data, &taskfile); err != nil {
		return fmt.Errorf("%s/Taskfile.yml: %w", localDir, err)
	}
	if _, ok := taskfile.Tasks[task]; !ok {
		return fmt.Errorf("cannot add task %q: %s/Taskfile.yml does not define it", task, localDir)
	}
	s.tasks = append(s.tasks, task)
	return nil
}

// replaces reports whether the project took over the file.
func (c Config) replaces(name string) bool {
	return slices.ContainsFunc(c.Overrides, func(o Override) bool { return covers(o.Replace, name) })
}

func covers(target, name string) bool {
	target = strings.TrimSuffix(target, "/")
	return target != "" && (name == target || strings.HasPrefix(name, target+"/"))
}

// changeFiles applies the merge and replace overrides. Locked files carry checks that no project can turn off.
func changeFiles(files map[string][]byte, overrides []Override, locked []string) error {
	for _, o := range overrides {
		target := o.Merge + o.Replace
		if target == "" {
			continue
		}
		var names []string
		for _, name := range slices.Sorted(maps.Keys(files)) {
			if !covers(target, name) {
				continue
			}
			if slices.Contains(locked, name) {
				return fmt.Errorf("cannot override %s: %s is locked, because every project needs what it does", target, name)
			}
			names = append(names, name)
		}
		if len(names) == 0 {
			return fmt.Errorf("cannot override %s: ply does not generate it", target)
		}
		if o.Merge == "" {
			for _, name := range names {
				delete(files, name)
			}
			continue
		}
		merged, err := mergeInto(target, files[target], o.With)
		if err != nil {
			return fmt.Errorf("merge into %s: %w", target, err)
		}
		files[target] = merged
	}
	return nil
}

func mergeInto(name string, content []byte, with map[string]any) ([]byte, error) {
	ext := path.Ext(name)
	if ext != ".yml" && ext != ".yaml" && ext != ".json" {
		return nil, errors.New("only YAML or JSON files can be merged")
	}
	var base map[string]any
	if err := yaml.Unmarshal(content, &base); err != nil { // JSON is valid YAML
		return nil, err
	}
	if err := mergeMaps(base, with, ""); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if ext == ".json" {
		encoder := json.NewEncoder(&out)
		encoder.SetEscapeHTML(false) // keeps && in commands readable
		encoder.SetIndent("", "  ")
		err := encoder.Encode(base)
		return out.Bytes(), err
	}
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	err := encoder.Encode(base)
	return out.Bytes(), err
}

func mergeMaps(base, with map[string]any, parent string) error {
	for _, key := range slices.Sorted(maps.Keys(with)) {
		old, exists := base[key]
		oldMap, oldIsMap := old.(map[string]any)
		oldList, oldIsList := old.([]any)
		newMap, newIsMap := with[key].(map[string]any)
		newList, newIsList := with[key].([]any)
		switch {
		case exists && (oldIsMap != newIsMap || oldIsList != newIsList):
			return fmt.Errorf("%s%s has another type in the standard", parent, key)
		case oldIsMap:
			if err := mergeMaps(oldMap, newMap, parent+key+"."); err != nil {
				return err
			}
		case oldIsList:
			base[key] = slices.Concat(oldList, newList)
		default:
			base[key] = with[key]
		}
	}
	return nil
}
