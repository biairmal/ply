package cli

import (
	"bytes"
	"testing"
)

func TestVersionPrintsBuildInfo(t *testing.T) {
	var out bytes.Buffer
	cmd := NewRootCmd(BuildInfo{Version: "1.2.3", Commit: "abc1234", Date: "2026-12-20"})
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("ply version: %v", err)
	}

	want := "ply 1.2.3 (commit abc1234, built 2026-12-20)\n"
	if got := out.String(); got != want {
		t.Errorf("ply version printed %q, want %q", got, want)
	}
}

func TestVersionRejectsArguments(t *testing.T) {
	cmd := NewRootCmd(BuildInfo{})
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetErr(&bytes.Buffer{})
	cmd.SetArgs([]string{"version", "extra"})

	if err := cmd.Execute(); err == nil {
		t.Error("ply version extra succeeded, want an error")
	}
}
