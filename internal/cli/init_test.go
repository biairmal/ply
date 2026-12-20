package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (string, error) {
	var out bytes.Buffer
	cmd := NewRootCmd(BuildInfo{Version: "dev"})
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func TestInitSetsUpAProject(t *testing.T) {
	dir := t.TempDir()
	out, err := run("init", "--stack", "go", "--dir", dir)
	if err != nil {
		t.Fatalf("ply init: %v\n%s", err, out)
	}
	for _, name := range []string{
		".ply.yml", ".ply.lock", "AGENTS.md", "CLAUDE.md", "Taskfile.yml", "lefthook.yml", "mise.toml", ".golangci.yml",
		".claude/settings.json", ".claude/skills/work/playbooks/feature.md", ".agents/skills/work/SKILL.md",
	} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Error(err)
		}
	}
	if !strings.Contains(out, "mise install") {
		t.Errorf("output does not say what to do next:\n%s", out)
	}
}

func TestInitNeedsAStack(t *testing.T) {
	if _, err := run("init", "--dir", t.TempDir()); err == nil || !strings.Contains(err.Error(), "stack") {
		t.Errorf("error = %v, want one naming the stack flag", err)
	}
}

func TestRenderReportsWhatChanged(t *testing.T) {
	dir := t.TempDir()
	if out, err := run("init", "--stack", "go", "--dir", dir); err != nil {
		t.Fatalf("ply init: %v\n%s", err, out)
	}
	if out, err := run("render", "--dir", dir); err != nil || out != "Nothing to change.\n" {
		t.Errorf("render after init = %q, %v", out, err)
	}
	config := "stacks: [go]\nproviders: [claude, codex]\noverrides:\n  - {set: coverage_min, to: 60, reason: Legacy code.}\n"
	if err := os.WriteFile(filepath.Join(dir, ".ply.yml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := run("render", "--dir", dir); err != nil || !strings.Contains(out, "changed Taskfile.yml\n") {
		t.Errorf("render after a change = %q, %v", out, err)
	}
}
