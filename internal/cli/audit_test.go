package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditFailsOnlyOnErrors(t *testing.T) {
	dir := t.TempDir()
	if out, err := run("init", "--stack", "go", "--dir", dir); err != nil {
		t.Fatalf("ply init: %v\n%s", err, out)
	}
	out, err := run("audit", "--dir", dir)
	if err != nil || !strings.Contains(out, "ok    core:secrets") || !strings.Contains(out, "No problems found.") {
		t.Errorf("clean audit: %v\n%s", err, out)
	}
	if out, err := sync(t, dir, "", "--yes"); err != nil {
		t.Fatalf("ply sync: %v\n%s", err, out)
	}
	if out, err := run("audit", "--dir", dir); err != nil || !strings.Contains(out, "Warnings") {
		t.Errorf("audit with a warning: %v\n%s", err, out)
	}

	if err := os.WriteFile(filepath.Join(dir, "lefthook.yml"), []byte("mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := run("audit", "--dir", dir); err == nil || !strings.Contains(out, "lefthook.yml") {
		t.Errorf("audit with a hand edit: %v\n%s", err, out)
	}

	cmd := NewRootCmd(BuildInfo{Version: "dev"})
	var stdout, stderr strings.Builder
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"audit", "--json", "--dir", dir})
	if err := cmd.Execute(); err == nil {
		t.Error("--json hides the failure")
	}
	var report struct {
		Errors []struct{ Subject string } `json:"errors"`
	}
	if err := json.Unmarshal([]byte(stdout.String()), &report); err != nil || len(report.Errors) != 1 {
		t.Errorf("json = %s (%v)", stdout.String(), err)
	}
}
