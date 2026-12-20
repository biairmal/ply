package project

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func initProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := Init(dir, fixture(), both(), "dev", false); err != nil {
		t.Fatal(err)
	}
	return dir
}

func render(t *testing.T, dir string, force bool) []string {
	t.Helper()
	changes, err := Render(dir, fixture(), "dev", force)
	if err != nil {
		t.Fatal(err)
	}
	return describe(changes)
}

func describe(changes []Change) []string {
	var out []string
	for _, change := range changes {
		out = append(out, change.String())
	}
	return out
}

func configure(t *testing.T, dir, config string) {
	t.Helper()
	writeFile(t, dir, configName, "stacks: [go]\nproviders: [claude, codex]\n"+config)
}

func exists(t *testing.T, dir, name string) bool {
	t.Helper()
	_, err := os.Stat(filepath.Join(dir, name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

func TestRenderAfterInitChangesNothing(t *testing.T) {
	if changes := render(t, initProject(t), false); len(changes) != 0 {
		t.Errorf("changes = %v", changes)
	}
}

func TestRenderAppliesOverridesAndKeepsNotes(t *testing.T) {
	dir := initProject(t)
	writeFile(t, dir, "AGENTS.md", read(t, dir, "AGENTS.md")+"Our note.\n")
	configure(t, dir, "overrides:\n  - set: coverage_min\n    to: 60\n    reason: Legacy importer.\n")

	if got, want := render(t, dir, false), []string{"changed .ply.lock", "changed Taskfile.yml"}; !slices.Equal(got, want) {
		t.Errorf("changes = %v, want %v", got, want)
	}
	if !strings.Contains(read(t, dir, "Taskfile.yml"), "COVERAGE_MIN: 60") {
		t.Error("coverage minimum not changed")
	}
	if !strings.HasSuffix(read(t, dir, "AGENTS.md"), "Our note.\n") {
		t.Error("the note is gone")
	}
	if changes := render(t, dir, false); len(changes) != 0 {
		t.Errorf("second render changes = %v", changes)
	}
}

func TestRenderRefusesToOverwriteHandEdits(t *testing.T) {
	dir := initProject(t)
	writeFile(t, dir, "lefthook.yml", "mine\n")
	writeFile(t, dir, "AGENTS.md", strings.Replace(read(t, dir, "AGENTS.md"), "Core rules.", "Mine.", 1))
	configure(t, dir, "overrides:\n  - {set: coverage_min, to: 60, reason: x}\n")

	_, err := Render(dir, fixture(), "dev", false)
	if err == nil || !strings.Contains(err.Error(), "lefthook.yml") || !strings.Contains(err.Error(), "AGENTS.md") {
		t.Fatalf("error = %v, want one listing both files", err)
	}
	if strings.Contains(read(t, dir, "Taskfile.yml"), "60") || read(t, dir, "lefthook.yml") != "mine\n" {
		t.Error("a refused render changed files")
	}
	render(t, dir, true)
	if read(t, dir, "lefthook.yml") == "mine\n" {
		t.Error("--force kept the hand edit")
	}
}

func TestRenderRestoresDeletedFiles(t *testing.T) {
	dir := initProject(t)
	if err := os.Remove(filepath.Join(dir, "mise.toml")); err != nil {
		t.Fatal(err)
	}
	if got := render(t, dir, false); !slices.Equal(got, []string{"added mise.toml"}) {
		t.Errorf("changes = %v", got)
	}
}

func TestRenderIgnoresWindowsLineEndings(t *testing.T) {
	dir := initProject(t)
	for _, name := range []string{"Taskfile.yml", "AGENTS.md", lockName, configName} {
		writeFile(t, dir, name, strings.ReplaceAll(read(t, dir, name), "\n", "\r\n"))
	}
	if changes := render(t, dir, false); len(changes) != 0 {
		t.Errorf("changes = %v", changes)
	}
}

func TestRenderRemovesFilesOfADroppedProvider(t *testing.T) {
	dir := initProject(t)
	writeFile(t, dir, ".claude/settings.local.json", "{}\n")
	writeFile(t, dir, configName, "stacks: [go]\nproviders: [codex]\n")
	render(t, dir, false)
	if exists(t, dir, "CLAUDE.md") || exists(t, dir, ".claude/skills/work/SKILL.md") {
		t.Error("claude's generated files are still there")
	}
	if !exists(t, dir, ".claude/settings.local.json") {
		t.Error("removed a file that ply did not write")
	}
}

func TestRenderKeepsHandEditsOfADroppedProvider(t *testing.T) {
	dir := initProject(t)
	writeFile(t, dir, "CLAUDE.md", "mine\n")
	writeFile(t, dir, configName, "stacks: [go]\nproviders: [codex]\n")
	if _, err := Render(dir, fixture(), "dev", false); err == nil || !strings.Contains(err.Error(), "CLAUDE.md") {
		t.Fatalf("error = %v, want one naming CLAUDE.md", err)
	}
	if read(t, dir, "CLAUDE.md") != "mine\n" {
		t.Error("the hand edit is gone")
	}
}

func TestRenderLeavesReplacedFilesAlone(t *testing.T) {
	dir := initProject(t)
	writeFile(t, dir, ".golangci.yml", "mine\n")
	configure(t, dir, "overrides:\n  - {replace: .golangci.yml, reason: x}\n")
	render(t, dir, false)
	if read(t, dir, ".golangci.yml") != "mine\n" {
		t.Error("ply changed a replaced file")
	}
	configure(t, dir, "")
	if _, err := Render(dir, fixture(), "dev", false); err == nil || !strings.Contains(err.Error(), ".golangci.yml") {
		t.Errorf("error = %v, want a refusal to take the file back", err)
	}
}

func TestRenderRejectsBadConfig(t *testing.T) {
	dir := initProject(t)
	configure(t, dir, "override: []\n")
	if _, err := Render(dir, fixture(), "dev", false); err == nil || !strings.Contains(err.Error(), "override") {
		t.Errorf("error = %v, want one naming the unknown key", err)
	}
	if _, err := Render(t.TempDir(), fixture(), "dev", false); err == nil || !strings.Contains(err.Error(), "ply init") {
		t.Errorf("error = %v, want one pointing to ply init", err)
	}
}
