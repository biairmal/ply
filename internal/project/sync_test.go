package project

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

// newer returns the fixture standards with a changed core rule.
func newer(t *testing.T) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	err := fs.WalkDir(fixture(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(fixture(), name)
		out[name] = &fstest.MapFile{Data: []byte(strings.ReplaceAll(string(content), "Core rules.", "New core rules."))}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func planSync(t *testing.T, dir string, fsys fs.FS, version string) *Plan {
	t.Helper()
	plan, err := NewPlan(dir, fsys, version)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestRenderRefusesToUpdateTheStandards(t *testing.T) {
	dir := initProject(t)
	before := read(t, dir, "AGENTS.md")
	for name, try := range map[string]func() error{
		"new layers":  func() error { _, err := Render(dir, newer(t), "dev", true); return err },
		"new version": func() error { _, err := Render(dir, fixture(), "v9.0.0", true); return err },
	} {
		if err := try(); err == nil || !strings.Contains(err.Error(), "ply sync") {
			t.Errorf("%s: error = %v, want one pointing to ply sync", name, err)
		}
	}
	if read(t, dir, "AGENTS.md") != before {
		t.Error("a refused render changed AGENTS.md")
	}
}

func TestSyncShowsThenWritesTheNewStandards(t *testing.T) {
	dir := initProject(t)
	writeFile(t, dir, "AGENTS.md", strings.ReplaceAll(read(t, dir, "AGENTS.md")+"Our note.\n", "\n", "\r\n"))
	before := read(t, dir, "AGENTS.md")

	plan := planSync(t, dir, newer(t), "v0.2.0")
	if plan.From != "dev" || plan.To != "v0.2.0" {
		t.Errorf("from %q to %q", plan.From, plan.To)
	}
	var diff string
	for _, change := range plan.Changes {
		if change.Name == "AGENTS.md" {
			diff = change.Diff()
		}
	}
	if !strings.Contains(diff, "\n-Core rules.\n+New core rules.\n") || strings.Contains(diff, "Our note") {
		t.Errorf("diff =\n%s", diff)
	}
	if read(t, dir, "AGENTS.md") != before {
		t.Error("planning changed a file")
	}

	if err := plan.Write(false); err != nil {
		t.Fatal(err)
	}
	after := read(t, dir, "AGENTS.md")
	if !strings.Contains(after, "New core rules.") || !strings.HasSuffix(after, "Our note.\n") {
		t.Errorf("AGENTS.md =\n%s", after)
	}
	if !strings.Contains(read(t, dir, lockName), `ply: "v0.2.0"`) {
		t.Error("the lock still has the old version")
	}
	if plan := planSync(t, dir, newer(t), "v0.2.0"); len(plan.Changes) != 0 {
		t.Errorf("a second sync would change %v", plan.Changes)
	}
}

func TestSyncKeepsHandEdits(t *testing.T) {
	dir := initProject(t)
	writeFile(t, dir, "lefthook.yml", "mine\n")
	plan := planSync(t, dir, newer(t), "dev")
	if err := plan.Write(false); err == nil || !strings.Contains(err.Error(), "lefthook.yml") {
		t.Fatalf("error = %v, want one naming lefthook.yml", err)
	}
	if read(t, dir, "lefthook.yml") != "mine\n" {
		t.Error("the hand edit is gone")
	}
}

func TestSyncStopsWhenAFileChangesAfterThePreview(t *testing.T) {
	dir := initProject(t)
	plan := planSync(t, dir, newer(t), "dev")
	writeFile(t, dir, "AGENTS.md", read(t, dir, "AGENTS.md")+"Written meanwhile.\n")
	if err := plan.Write(true); err == nil || !strings.Contains(err.Error(), "AGENTS.md") {
		t.Fatalf("error = %v, want one naming AGENTS.md", err)
	}
	if !strings.HasSuffix(read(t, dir, "AGENTS.md"), "Written meanwhile.\n") {
		t.Error("the new note is gone")
	}
}
