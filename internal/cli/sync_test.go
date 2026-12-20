package cli

import (
	"bytes"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// sync runs `ply sync` with a newer version than the one that set up the project.
func sync(t *testing.T, dir, input string, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := NewRootCmd(BuildInfo{Version: "v9.0.0"})
	cmd.SetIn(strings.NewReader(input))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(append([]string{"sync", "--dir", dir}, args...))
	err := cmd.Execute()
	return out.String(), err
}

func TestSyncAsksBeforeItWrites(t *testing.T) {
	tests := []struct {
		name, input string
		args        []string
		wantWritten bool
		wantErr     string
	}{
		{"yes", "y\n", nil, true, ""},
		{"no", "n\n", nil, false, ""},
		{"just enter", "\n", nil, false, ""},
		{"nobody to ask", "", nil, false, "--yes"},
		{"--yes", "", []string{"--yes"}, true, ""},
		{"--stat", "y\n", []string{"--stat"}, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if out, err := run("init", "--stack", "go", "--dir", dir); err != nil {
				t.Fatalf("ply init: %v\n%s", err, out)
			}
			out, err := sync(t, dir, tt.input, tt.args...)
			if tt.wantErr == "" && err != nil || tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Errorf("error = %v, want %q\n%s", err, tt.wantErr, out)
			}
			lock, err := fs.ReadFile(os.DirFS(dir), ".ply.lock")
			if err != nil {
				t.Fatal(err)
			}
			if written := strings.Contains(string(lock), "v9.0.0"); written != tt.wantWritten {
				t.Errorf("written = %v, want %v\n%s", written, tt.wantWritten, out)
			}
			if !strings.Contains(out, "dev -> v9.0.0") {
				t.Errorf("output does not name the versions:\n%s", out)
			}
		})
	}
}
