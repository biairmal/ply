package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/biairmal/ply/internal/standards"
)

// Report is what Audit found.
type Report struct {
	LockedChecks []LockedCheck  `json:"locked_checks"`
	Errors       []Finding      `json:"errors"`
	Warnings     []Finding      `json:"warnings"`
	Overrides    []OverrideNote `json:"overrides"`
}

// LockedCheck is a check that no project can turn off. OK means that all files that run the locked checks
// are as ply wrote them.
type LockedCheck struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
}

// Finding is one problem, with the file or rule that has it.
type Finding struct {
	Subject string `json:"subject"`
	Message string `json:"message"`
}

// OverrideNote is one change that the project makes to the standards, and why.
type OverrideNote struct {
	Change string `json:"change"`
	Reason string `json:"reason"`
}

// Audit checks the project in dir against its .ply.yml, its lock and the standards in this ply. It changes nothing.
func Audit(dir string, fsys fs.FS, version string) (*Report, error) {
	project := os.DirFS(filepath.Clean(dir))
	cfg, err := readConfig(project)
	if err != nil {
		return nil, err
	}
	plan, err := NewPlan(dir, fsys, version)
	if err != nil {
		return nil, err
	}
	layers, err := selectLayers(fsys, cfg.Stacks)
	if err != nil {
		return nil, err
	}
	unenforced, err := unenforcedRules(project)
	if err != nil {
		return nil, err
	}

	// Empty lists, not null, in the JSON.
	report := &Report{LockedChecks: []LockedCheck{}, Errors: plan.problems(), Warnings: []Finding{}, Overrides: []OverrideNote{}}
	if plan.outdated {
		report.Warnings = append(report.Warnings, Finding{lockName, fmt.Sprintf(
			"has the standards of ply %s, and this ply is %s: run ply sync to see the difference", plan.From, plan.To)})
	}
	for _, rule := range unenforced {
		report.Warnings = append(report.Warnings, Finding{rule, "is a written rule only: no tool enforces it"})
	}
	for _, o := range cfg.Overrides {
		report.Overrides = append(report.Overrides, OverrideNote{Change: o.describe(), Reason: o.Reason})
	}

	locked := lockedFiles(layers)
	ok := !slices.ContainsFunc(report.Errors, func(f Finding) bool { return slices.Contains(locked, f.Subject) })
	for _, layer := range layers {
		for _, check := range layer.Locked {
			report.LockedChecks = append(report.LockedChecks, LockedCheck{Name: layer.Name + ":" + check, OK: ok})
		}
	}
	return report, nil
}

// problems explains each planned change that newer standards do not explain.
func (p *Plan) problems() []Finding {
	found := []Finding{}
	var lock *Change
	for _, change := range p.Changes {
		switch {
		case change.Name == lockName:
			lock = &change
		case slices.Contains(p.HandEdits, change.Name):
			found = append(found, Finding{change.Name, "was edited by hand"})
		case change.old == nil && (!p.outdated || p.had[change.Name] != ""):
			found = append(found, Finding{change.Name, "is missing: run ply render"})
		case p.outdated:
		case change.new == nil:
			found = append(found, Finding{change.Name, "is no longer part of the setup: run ply render"})
		default:
			found = append(found, Finding{change.Name, "does not match .ply.yml: run ply render"})
		}
	}
	switch {
	case lock == nil || p.outdated:
	case lock.old == nil:
		found = append(found, Finding{lockName, "is missing: run ply render"})
	case len(found) == 0:
		found = append(found, Finding{lockName, "does not match the files: run ply render"})
	}
	return found
}

func (o Override) describe() string {
	switch {
	case o.Set != "":
		return "set " + o.Set + " to " + o.To
	case o.Add != "":
		return "add " + o.Add
	case o.Merge != "":
		return "merge into " + o.Merge
	default:
		return "replace " + o.Replace
	}
}

// lockedFiles returns the files that the locked checks need.
func lockedFiles(layers []standards.Layer) []string {
	locked := []string{"AGENTS.md", "Taskfile.yml", "lefthook.yml", "mise.toml"}
	for _, layer := range layers {
		for _, file := range layer.Files {
			if file.Locked {
				locked = append(locked, file.To)
			}
		}
	}
	return locked
}

// unenforcedRules returns the rules in the "Rule | Enforced by" tables of AGENTS.md that only people and agents uphold.
func unenforcedRules(project fs.FS) ([]string, error) {
	content, err := fs.ReadFile(project, "AGENTS.md")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rules []string
	for line := range strings.Lines(string(content)) {
		row, ok := strings.CutSuffix(strings.TrimSpace(line), "|")
		if !ok {
			continue
		}
		i := strings.LastIndex(row, "|")
		if i > 0 && strings.EqualFold(strings.TrimSpace(row[i+1:]), "written rule only") {
			rules = append(rules, strings.Trim(row[:i], "| "))
		}
	}
	return rules, nil
}
