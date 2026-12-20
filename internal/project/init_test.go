package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // reads from the test's own folder
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInitWritesTheProject(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "go.mod", "module x\n")
	written, err := Init(dir, fixture(), both(), "dev", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range written {
		read(t, dir, strings.TrimPrefix(name, "added "))
	}
	if got := read(t, dir, ".ply.yml"); !strings.Contains(got, "stacks: [go]\nproviders: [claude, codex]\n") {
		t.Errorf(".ply.yml =\n%s", got)
	}
	if !strings.Contains(read(t, dir, "Taskfile.yml"), "go:lint") {
		t.Error("Taskfile.yml does not run the stack's checks")
	}
	if read(t, dir, "go.mod") != "module x\n" {
		t.Error("go.mod changed")
	}
}

func TestInitRefusesToReplaceFiles(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "AGENTS.md", "mine\n")
	writeFile(t, dir, "Taskfile.yml", "mine\n")

	_, err := Init(dir, fixture(), both(), "dev", false)
	if err == nil || !strings.Contains(err.Error(), "AGENTS.md") || !strings.Contains(err.Error(), "Taskfile.yml") {
		t.Fatalf("error = %v, want one listing both files", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || read(t, dir, "AGENTS.md") != "mine\n" {
		t.Errorf("a refused init changed the folder: %v", entries)
	}
}

func TestInitRefusesASecondRun(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, fixture(), both(), "dev", false); err != nil {
		t.Fatal(err)
	}
	if _, err := Init(dir, fixture(), both(), "dev", false); err == nil || !strings.Contains(err.Error(), ".ply.yml") {
		t.Errorf("error = %v, want one naming .ply.yml", err)
	}
}

func TestInitForceReplacesFilesAndKeepsProjectNotes(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, fixture(), both(), "dev", false); err != nil {
		t.Fatal(err)
	}
	const note = "\nDeploys go out on Tuesdays.\n"
	writeFile(t, dir, "AGENTS.md", strings.Replace(read(t, dir, "AGENTS.md"), "Core rules.", "Edited.", 1)+note)
	writeFile(t, dir, "Taskfile.yml", "mine\n")

	if _, err := Init(dir, fixture(), both(), "dev", true); err != nil {
		t.Fatal(err)
	}
	agents := read(t, dir, "AGENTS.md")
	if !strings.HasSuffix(agents, note) || !strings.Contains(agents, "Core rules.") {
		t.Errorf("AGENTS.md =\n%s", agents)
	}
	if !strings.Contains(read(t, dir, "Taskfile.yml"), "go:lint") {
		t.Error("--force did not replace Taskfile.yml")
	}
}

func TestInitForceKeepsHandWrittenAgentsFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "AGENTS.md", "# Mine\n\nUse tabs.\n")
	if _, err := Init(dir, fixture(), both(), "dev", true); err != nil {
		t.Fatal(err)
	}
	if agents := read(t, dir, "AGENTS.md"); !strings.HasSuffix(agents, notesMarker+"# Mine\n\nUse tabs.\n") {
		t.Errorf("AGENTS.md =\n%s", agents)
	}
}

func TestInitForceFindsNotesInWindowsLineEndings(t *testing.T) {
	dir := t.TempDir()
	if _, err := Init(dir, fixture(), both(), "dev", false); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "AGENTS.md", strings.ReplaceAll(read(t, dir, "AGENTS.md")+"Note.\n", "\n", "\r\n"))
	if _, err := Init(dir, fixture(), both(), "dev", true); err != nil {
		t.Fatal(err)
	}
	agents := strings.ReplaceAll(read(t, dir, "AGENTS.md"), "\r\n", "\n")
	if strings.Count(agents, "Core rules.") != 1 || !strings.HasSuffix(agents, notesMarker+"Note.\n") {
		t.Errorf("AGENTS.md =\n%s", agents)
	}
}
