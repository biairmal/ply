package project

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	embedded "github.com/biairmal/ply/standards"
)

func withOverrides(overrides ...Override) Config {
	cfg := both()
	for i := range overrides {
		if overrides[i].Reason == "" {
			overrides[i].Reason = "because"
		}
	}
	cfg.Overrides = overrides
	return cfg
}

func composeLocal(t *testing.T, local fs.FS, cfg Config) map[string]string {
	t.Helper()
	files, err := Compose(fixture(), local, cfg, "dev")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for name, content := range files {
		got[name] = string(content)
	}
	return got
}

func TestSetChangesSettings(t *testing.T) {
	files := composeLocal(t, fstest.MapFS{}, withOverrides(
		Override{Set: "coverage_min", To: "60"},
		Override{Set: "tools.go", To: "1.2.4"},
		Override{Set: "tools.node", To: "24"},
		Override{Set: "sast_baseline", To: "abc123"},
	))
	for name, want := range map[string]string{
		"Taskfile.yml": "    vars: &settings\n      COVERAGE_MIN: 60\n      SAST_BASELINE: \"abc123\"\n      SECRETS_BASELINE: \"\"\n",
		"mise.toml":    "\"go\" = \"1.2.4\"\n\"node\" = \"24\"\n",
	} {
		if !strings.Contains(files[name], want) {
			t.Errorf("%s =\n%s\nwant it to contain\n%s", name, files[name], want)
		}
	}
}

func TestAddRunsTheProjectsOwnTask(t *testing.T) {
	local := fstest.MapFS{"Taskfile.yml": {Data: []byte("version: \"3\"\ntasks:\n  docs:check: echo ok\n")}}
	files := composeLocal(t, local, withOverrides(Override{Add: "docs:check"}))
	if !strings.Contains(files["Taskfile.yml"], "      - task: go:vuln\n      - task: docs:check\n") {
		t.Errorf("Taskfile.yml =\n%s", files["Taskfile.yml"])
	}
}

func TestMergeKeepsTheStandardAndAddsToIt(t *testing.T) {
	files := composeLocal(t, fstest.MapFS{}, withOverrides(
		Override{Merge: ".golangci.yml", With: map[string]any{
			"linters": map[string]any{"enable": []any{"gocyclo"}, "settings": map[string]any{"x": 1}},
		}},
		Override{Merge: ".claude/settings.json", With: map[string]any{"permissions": map[string]any{"allow": []any{"Bash(task:*)"}}}},
	))
	for _, want := range []string{"- errcheck", "- gocyclo", "x: 1"} {
		if !strings.Contains(files[".golangci.yml"], want) {
			t.Errorf(".golangci.yml =\n%s\nwant it to contain %q", files[".golangci.yml"], want)
		}
	}
	if s := files[".claude/settings.json"]; !strings.HasPrefix(s, "{") || !strings.Contains(s, "verify-on-stop.sh") ||
		!strings.Contains(s, "Bash(task:*)") {
		t.Errorf("settings.json =\n%s", s)
	}
}

func TestReplaceLeavesFilesToTheProject(t *testing.T) {
	files := composeLocal(t, fstest.MapFS{}, withOverrides(
		Override{Replace: ".golangci.yml"}, Override{Replace: ".claude/skills/work"},
	))
	for name := range files {
		if name == ".golangci.yml" || strings.HasPrefix(name, ".claude/skills/work/") {
			t.Errorf("still generates %s", name)
		}
	}
	if strings.Contains(files[lockName], ".golangci.yml") {
		t.Error("the lock still lists .golangci.yml")
	}
	if files[".agents/skills/work/SKILL.md"] == "" {
		t.Error("the copy for codex is gone too")
	}
}

func TestLocalSkillsReachEveryProvider(t *testing.T) {
	local := fstest.MapFS{
		"skills/verify-app/SKILL.md":       {Data: []byte("---\nname: verify-app\ndescription: x\n---\n")},
		"skills/verify-app/features/in.md": {Data: []byte("Sign in.\n")},
	}
	files := composeLocal(t, local, both())
	for _, dir := range providers {
		if files[dir+"/verify-app/features/in.md"] == "" {
			t.Errorf("the skill is missing from %s", dir)
		}
	}
}

func TestComposeRejectsBadOverrides(t *testing.T) {
	skill := func(name string) fs.FS {
		return fstest.MapFS{"skills/" + name + "/SKILL.md": {Data: []byte("---\nname: " + name + "\ndescription: x\n---\n")}}
	}
	none := fstest.MapFS{}
	tests := []struct {
		name  string
		local fs.FS
		o     Override
		want  []string
	}{
		{"no reason", none, Override{Set: "coverage_min", To: "60", Reason: "  "}, []string{"coverage_min", "reason"}},
		{"no action", none, Override{}, []string{"override 1", "set, add, merge or replace"}},
		{"two actions", none, Override{Set: "coverage_min", To: "1", Add: "x"}, []string{"set, add, merge or replace"}},
		{"unknown setting", none, Override{Set: "coverage", To: "60"}, []string{`"coverage"`, "coverage_min"}},
		{"coverage is not a number", none, Override{Set: "coverage_min", To: "low"}, []string{"0 to 100"}},
		{"coverage is out of range", none, Override{Set: "coverage_min", To: "101"}, []string{"0 to 100"}},
		{"set without a value", none, Override{Set: "tools.go"}, []string{"tools.go", "to"}},
		{"baseline that is a command", none, Override{Set: "sast_baseline", To: "x; rm -rf ."}, []string{"sast_baseline"}},
		{"unknown task", none, Override{Add: "docs"}, []string{"docs", ".ply/local/Taskfile.yml"}},
		{"replace a locked file", none, Override{Replace: ".ply/tasks/core.yml"}, []string{".ply/tasks/core.yml", "locked"}},
		{"replace a folder with a locked file", none, Override{Replace: ".ply/tasks"}, []string{".ply/tasks/core.yml", "locked"}},
		{"replace the Taskfile", none, Override{Replace: "Taskfile.yml"}, []string{"Taskfile.yml", "locked"}},
		{"replace the lock", none, Override{Replace: ".ply.lock"}, []string{".ply.lock"}},
		{"replace an unknown file", none, Override{Replace: "nope.yml"}, []string{"nope.yml"}},
		{"merge into a locked file", none, Override{Merge: ".github/workflows/ci.yml", With: map[string]any{"a": 1}}, []string{"locked"}},
		{"merge into Markdown", none, Override{Merge: "CLAUDE.md", With: map[string]any{"a": 1}}, []string{"CLAUDE.md", "YAML or JSON"}},
		{"merge a list into a map", none, Override{Merge: ".golangci.yml", With: map[string]any{"linters": []any{"x"}}}, []string{"linters"}},
		{"local skill with a standard name", skill("work"), Override{Set: "coverage_min", To: "60"}, []string{"work", "replace"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := both()
			if tt.o.Reason == "" {
				tt.o.Reason = "because"
			}
			cfg.Overrides = []Override{tt.o}
			_, err := Compose(fixture(), tt.local, cfg, "dev")
			if err == nil {
				t.Fatal("Compose succeeded, want an error")
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not mention %q", err, want)
				}
			}
		})
	}
}

// No override may switch off the checks that the standards lock.
func TestEmbeddedLockedChecksCannotBeReplaced(t *testing.T) {
	for _, name := range []string{
		".gitleaks.toml", ".ply/tasks/core.yml", ".ply/tasks", ".ply/lefthook/core.yml", ".ply", ".github/workflows/ci.yml",
		"Taskfile.yml", "lefthook.yml", "mise.toml", "AGENTS.md",
	} {
		_, err := Compose(embedded.FS, fstest.MapFS{}, withOverrides(Override{Replace: name}), "dev")
		if err == nil || !strings.Contains(err.Error(), "locked") {
			t.Errorf("replace %s: error = %v, want a refusal", name, err)
		}
	}
}
