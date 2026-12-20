// Package standards loads the layers of coding standards that ply composes into projects.
package standards

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Layer is one set of standards, such as core or a stack, described by its manifest.yaml.
type Layer struct {
	// Name matches the layer's folder. Projects include the layer's Taskfile under this name.
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	// Instructions is the layer's section of AGENTS.md.
	Instructions string `yaml:"instructions"`
	Files        []File `yaml:"files"`
	// Verify lists the layer's tasks that `task verify` runs, in order.
	Verify []string `yaml:"verify"`
	// VerifyFast lists the Verify tasks that `task verify:fast` runs, for quick feedback during work.
	VerifyFast []string `yaml:"verify_fast"`
	// Locked lists the Verify tasks that no later layer or project can turn off.
	Locked []string `yaml:"locked"`
	// CoverageMin is the lowest allowed test coverage, in percent. Zero leaves it to earlier layers.
	CoverageMin int `yaml:"coverage_min"`
	// Tools maps mise tool names to pinned versions.
	Tools map[string]string `yaml:"tools"`

	// Skills are found from the layer's skills folder, not listed in the manifest.
	Skills []Skill `yaml:"-"`
	// Dir is the layer's folder in the file system it was loaded from.
	Dir string `yaml:"-"`
}

// File is a file that ply writes to a project. A From ending in .tmpl is a Go text/template.
type File struct {
	From   string `yaml:"from"`   // relative to the layer
	To     string `yaml:"to"`     // relative to the project
	Locked bool   `yaml:"locked"` // carries a locked check, so projects cannot change it
}

// Skill is one Agent Skill, found at skills/<name>/SKILL.md in a layer.
type Skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

const (
	manifestName = "manifest.yaml"
	skillsDir    = "skills"
)

// LoadAll reads core and every stack, in merge order, and checks them against each other.
func LoadAll(fsys fs.FS) ([]Layer, error) {
	stacks, err := fs.ReadDir(fsys, "stacks")
	if err != nil {
		return nil, fmt.Errorf("list stacks: %w", err)
	}
	dirs := []string{"core"}
	for _, stack := range stacks {
		dirs = append(dirs, path.Join("stacks", stack.Name()))
	}

	var layers []Layer
	skillOwner := map[string]string{}
	for _, dir := range dirs {
		layer, err := Load(fsys, dir)
		if err != nil {
			return nil, err
		}
		for _, skill := range layer.Skills {
			if owner, taken := skillOwner[skill.Name]; taken {
				return nil, fmt.Errorf("skill %q is in both %s and %s", skill.Name, owner, dir)
			}
			skillOwner[skill.Name] = dir
		}
		layers = append(layers, layer)
	}
	return layers, nil
}

// Load reads and validates the layer in dir.
func Load(fsys fs.FS, dir string) (Layer, error) {
	layer, err := load(fsys, dir)
	if err != nil {
		return Layer{}, fmt.Errorf("layer %s: %w", dir, err)
	}
	return layer, nil
}

func load(fsys fs.FS, dir string) (Layer, error) {
	data, err := fs.ReadFile(fsys, path.Join(dir, manifestName))
	if err != nil {
		return Layer{}, err
	}
	layer := Layer{Dir: dir}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&layer); err != nil {
		return Layer{}, fmt.Errorf("%s: %w", manifestName, err)
	}
	if err := layer.checkManifest(); err != nil {
		return Layer{}, fmt.Errorf("%s: %w", manifestName, err)
	}
	if layer.Skills, err = LoadSkills(fsys, path.Join(dir, skillsDir)); err != nil {
		return Layer{}, err
	}
	return layer, layer.checkFiles(fsys)
}

func (l Layer) checkManifest() error {
	if l.Name != path.Base(l.Dir) {
		return fmt.Errorf("name %q does not match the folder %q", l.Name, path.Base(l.Dir))
	}
	if l.Description == "" {
		return errors.New("description is empty")
	}
	for _, file := range l.Files {
		if !fs.ValidPath(file.To) || !filepath.IsLocal(filepath.FromSlash(file.To)) {
			return fmt.Errorf("target %q is not a path inside the project", file.To)
		}
	}
	for _, task := range slices.Concat(l.Locked, l.VerifyFast) {
		if !slices.Contains(l.Verify, task) {
			return fmt.Errorf("task %q is locked or fast, but not in verify", task)
		}
	}
	return nil
}

// checkFiles reports files that the manifest names but the layer lacks, and the reverse.
func (l Layer) checkFiles(fsys fs.FS) error {
	named := []string{l.Instructions}
	for _, file := range l.Files {
		named = append(named, file.From)
	}
	for _, name := range named {
		info, err := fs.Stat(fsys, path.Join(l.Dir, name))
		if err != nil {
			return err
		}
		if info.IsDir() {
			return fmt.Errorf("%q in %s is a folder, want a file", name, manifestName)
		}
	}
	return fs.WalkDir(fsys, l.Dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(name, l.Dir+"/")
		if rel != manifestName && !strings.HasPrefix(rel, skillsDir+"/") && !slices.Contains(named, rel) {
			return fmt.Errorf("%s is not named in %s", rel, manifestName)
		}
		return nil
	})
}

// validSkillName is the Agent Skills naming rule, which also limits names to 64 characters.
var validSkillName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// LoadSkills reads and checks the skills in dir, one per folder. A missing dir has none.
func LoadSkills(fsys fs.FS, dir string) ([]Skill, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var skills []Skill
	for _, entry := range entries {
		file := path.Join(dir, entry.Name(), "SKILL.md")
		data, err := fs.ReadFile(fsys, file)
		if err != nil {
			return nil, err
		}
		skill, err := parseSkill(string(data))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if skill.Name != entry.Name() {
			return nil, fmt.Errorf("%s: name %q does not match the folder", file, skill.Name)
		}
		skills = append(skills, skill)
	}
	return skills, nil
}

func parseSkill(content string) (Skill, error) {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	rest, opened := strings.CutPrefix(content, "---\n")
	frontmatter, _, closed := strings.Cut(rest, "\n---\n")
	if !opened || !closed {
		return Skill{}, errors.New("no YAML frontmatter between --- lines")
	}
	var skill Skill
	if err := yaml.Unmarshal([]byte(frontmatter), &skill); err != nil {
		return Skill{}, fmt.Errorf("frontmatter: %w", err)
	}
	if !validSkillName.MatchString(skill.Name) || len(skill.Name) > 64 {
		return Skill{}, fmt.Errorf("name %q must be lower-case words joined by hyphens, 64 characters at most", skill.Name)
	}
	if skill.Description == "" || len(skill.Description) > 1024 {
		return Skill{}, errors.New("description must be 1 to 1024 characters")
	}
	return skill, nil
}
