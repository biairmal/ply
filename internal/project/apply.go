package project

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
)

// apply composes the project's files and writes the ones that differ, plus extra. It removes files that
// ply once wrote and no longer generates. Without force it first checks that no hand edit would be lost.
func apply(root *os.Root, fsys fs.FS, cfg Config, version string, extra map[string][]byte, force bool) ([]string, error) {
	local, err := fs.Sub(root.FS(), localDir)
	if err != nil {
		return nil, err
	}
	files, err := Compose(fsys, local, cfg, version)
	if err != nil {
		return nil, err
	}
	generatedNow := slices.Collect(maps.Keys(files))
	maps.Copy(files, extra)
	written, err := readLock(root.FS())
	if err != nil {
		return nil, err
	}

	var changes, conflicts []string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		existing, err := root.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) {
			changes = append(changes, "added "+name)
			continue
		}
		if err != nil {
			return nil, err
		}
		existing = withLF(existing)
		generated := existing
		if name == "AGENTS.md" {
			var notes []byte
			generated, notes = splitNotes(existing)
			files[name] = append(files[name], notes...)
		}
		if bytes.Equal(existing, files[name]) {
			delete(files, name) // already up to date
			continue
		}
		changes = append(changes, "changed "+name)
		if name != lockName && contentHash(generated) != written[name] {
			conflicts = append(conflicts, name)
		}
	}

	var stale []string
	for _, name := range slices.Sorted(maps.Keys(written)) {
		if slices.Contains(generatedNow, name) || cfg.replaces(name) {
			continue
		}
		existing, err := root.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		stale = append(stale, name)
		changes = append(changes, "removed "+name)
		if contentHash(existing) != written[name] {
			conflicts = append(conflicts, name)
		}
	}
	if len(conflicts) > 0 && !force {
		return nil, fmt.Errorf("these files are not as ply wrote them. Move your changes to %s, %s or the notes in AGENTS.md, "+
			"or use --force to lose them:\n  %s", configName, localDir, strings.Join(conflicts, "\n  "))
	}
	return changes, write(root, files, stale)
}

// splitNotes separates the generated part of AGENTS.md from the project's notes. In a file without the
// marker, which ply did not write, all of it is notes.
func splitNotes(content []byte) (generated, notes []byte) {
	before, notes, marked := bytes.Cut(content, []byte(notesMarker))
	if !marked {
		return content, content
	}
	return content[:len(before)+len(notesMarker)], notes
}

// write saves the lock last, so that a write that stops halfway does not look like hand edits.
func write(root *os.Root, files map[string][]byte, stale []string) error {
	names := slices.Sorted(maps.Keys(files))
	if i := slices.Index(names, lockName); i >= 0 {
		names = append(slices.Delete(names, i, i+1), lockName)
	}
	for _, name := range stale {
		if err := root.Remove(name); err != nil {
			return err
		}
	}
	for _, name := range names {
		if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
			return err
		}
		if err := root.WriteFile(name, files[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}
