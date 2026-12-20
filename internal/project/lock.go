package project

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/biairmal/ply/internal/standards"
)

const lockName = ".ply.lock"

// lockFile records what the files were made from, so that later commands can find outdated layers and
// hand edits. The hash of AGENTS.md covers its generated part, which ends with notesMarker.
func lockFile(fsys fs.FS, layers []standards.Layer, files map[string][]byte, version string) ([]byte, error) {
	out := fmt.Appendf(nil, "# %s\nply: %q\nlayers:\n", header, version)
	for _, layer := range layers {
		hash, err := layerHash(fsys, layer.Dir)
		if err != nil {
			return nil, err
		}
		out = fmt.Appendf(out, "  %q: %s\n", layer.Name, hash)
	}
	out = append(out, "files:\n"...)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		out = fmt.Appendf(out, "  %q: %s\n", name, contentHash(files[name]))
	}
	return out, nil
}

// lock is the content of .ply.lock.
type lock struct {
	Ply    string            `yaml:"ply"`
	Layers map[string]string `yaml:"layers"`
	Files  map[string]string `yaml:"files"`
}

// outdated reports whether l was made with other standards than now. A project without a lock has none yet.
func (l lock) outdated(now lock) bool {
	if l.Ply == "" {
		return false
	}
	for name, hash := range now.Layers {
		if old, ok := l.Layers[name]; ok && old != hash {
			return true
		}
	}
	return l.Ply != now.Ply
}

func readLock(project fs.FS) (lock, error) {
	data, err := fs.ReadFile(project, lockName)
	if errors.Is(err, fs.ErrNotExist) {
		return lock{}, nil
	}
	if err != nil {
		return lock{}, err
	}
	return parseLock(data)
}

func parseLock(data []byte) (lock, error) {
	var l lock
	if err := yaml.Unmarshal(data, &l); err != nil {
		return lock{}, fmt.Errorf("%s: %w", lockName, err)
	}
	return l, nil
}

func layerHash(fsys fs.FS, dir string) (string, error) {
	var all bytes.Buffer
	err := fs.WalkDir(fsys, dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(fsys, name)
		fmt.Fprintf(&all, "%s %s\n", name, contentHash(content))
		return err
	})
	return contentHash(all.Bytes()), err
}

// contentHash is the same for a file with Windows line endings.
func contentHash(content []byte) string {
	return fmt.Sprintf("sha256:%x", sha256.Sum256(withLF(content)))
}

// withLF undoes the Windows line endings that git can add on checkout.
func withLF(content []byte) []byte {
	return bytes.ReplaceAll(content, []byte("\r\n"), []byte("\n"))
}
