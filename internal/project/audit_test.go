package project

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func audit(t *testing.T, dir string) *Report {
	t.Helper()
	report, err := Audit(dir, fixture(), "dev")
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func wantFinding(t *testing.T, findings []Finding, parts ...string) {
	t.Helper()
	if !slices.ContainsFunc(findings, func(f Finding) bool {
		return !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(f.Subject+": "+f.Message, p) })
	}) {
		t.Errorf("findings = %+v, want one with %q", findings, parts)
	}
}

func TestAuditOfACleanProject(t *testing.T) {
	report := audit(t, initProject(t))
	if len(report.Errors) != 0 || len(report.Warnings) != 0 || len(report.Overrides) != 0 {
		t.Errorf("report = %+v", report)
	}
	if want := []LockedCheck{{Name: "core:secrets", OK: true}}; !slices.Equal(report.LockedChecks, want) {
		t.Errorf("locked checks = %+v, want %+v", report.LockedChecks, want)
	}
}

func TestAuditFindsProblems(t *testing.T) {
	remove := func(name string) func(*testing.T, string) {
		return func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	edit := func(name string) func(*testing.T, string) {
		return func(t *testing.T, dir string) { writeFile(t, dir, name, read(t, dir, name)+"# mine\n") }
	}
	tests := []struct {
		name     string
		change   func(*testing.T, string)
		want     []string
		lockedOK bool
	}{
		{"hand edit", edit(".golangci.yml"), []string{".golangci.yml", "by hand"}, true},
		{"hand edit of a locked file", edit(".ply/tasks/core.yml"), []string{".ply/tasks/core.yml", "by hand"}, false},
		{"missing file", remove("CLAUDE.md"), []string{"CLAUDE.md", "missing"}, true},
		{"missing locked file", remove("Taskfile.yml"), []string{"Taskfile.yml", "missing"}, false},
		{"missing lock", remove(lockName), []string{lockName, "missing"}, true},
		{"settings not rendered", func(t *testing.T, dir string) {
			configure(t, dir, "overrides:\n  - {set: coverage_min, to: 60, reason: x}\n")
		}, []string{"Taskfile.yml", "ply render"}, false},
		{"left over file", func(t *testing.T, dir string) {
			writeFile(t, dir, configName, "stacks: [go]\nproviders: [codex]\n")
		}, []string{"CLAUDE.md", "no longer"}, true},
		{"edited together with the lock", func(t *testing.T, dir string) {
			old := contentHash([]byte(read(t, dir, ".ply/tasks/core.yml")))
			edit(".ply/tasks/core.yml")(t, dir)
			hash := contentHash([]byte(read(t, dir, ".ply/tasks/core.yml")))
			writeFile(t, dir, lockName, strings.Replace(read(t, dir, lockName), old, hash, 1))
		}, []string{".ply/tasks/core.yml", "ply render"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := initProject(t)
			tt.change(t, dir)
			report := audit(t, dir)
			wantFinding(t, report.Errors, tt.want...)
			if got := report.LockedChecks[0].OK; got != tt.lockedOK {
				t.Errorf("locked check ok = %v, want %v", got, tt.lockedOK)
			}
		})
	}
}

func TestAuditWarnsAboutOtherStandards(t *testing.T) {
	dir := initProject(t)
	report, err := Audit(dir, newer(t), "v0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Errors) != 0 {
		t.Errorf("errors = %+v", report.Errors)
	}
	wantFinding(t, report.Warnings, "dev", "v0.2.0", "ply sync")

	writeFile(t, dir, "lefthook.yml", "mine\n")
	if report, err = Audit(dir, newer(t), "v0.2.0"); err != nil {
		t.Fatal(err)
	}
	wantFinding(t, report.Errors, "lefthook.yml", "by hand")
}

func TestAuditListsOverridesAndUnenforcedRules(t *testing.T) {
	dir := initProject(t)
	configure(t, dir, "overrides:\n  - {set: coverage_min, to: 60, reason: Legacy importer.}\n")
	render(t, dir, false)
	writeFile(t, dir, "AGENTS.md", strings.ReplaceAll(read(t, dir, "AGENTS.md")+
		"| Rule | Enforced by |\n|---|---|\n| Names are clear | written rule only |\n| Tests run | `task test` |\n", "\n", "\r\n"))

	report := audit(t, dir)
	if want := []OverrideNote{{Change: "set coverage_min to 60", Reason: "Legacy importer."}}; !slices.Equal(report.Overrides, want) {
		t.Errorf("overrides = %+v, want %+v", report.Overrides, want)
	}
	if len(report.Errors) != 0 || len(report.Warnings) != 1 {
		t.Errorf("report = %+v", report)
	}
	wantFinding(t, report.Warnings, "Names are clear")
}

func TestAuditNeedsAValidProject(t *testing.T) {
	if _, err := Audit(t.TempDir(), fixture(), "dev"); err == nil || !strings.Contains(err.Error(), "ply init") {
		t.Errorf("error = %v, want one pointing to ply init", err)
	}
}
