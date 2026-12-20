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

// Init sets up the project in dir and returns the files it wrote. It writes nothing when a file that it
// would change already exists, unless force is set. Even then it keeps the notes in AGENTS.md.
func Init(dir string, fsys fs.FS, cfg Config, version string, force bool) ([]string, error) {
	files, err := Compose(fsys, cfg, version)
	if err != nil {
		return nil, err
	}
	files[configName] = cfg.file()
	names := slices.Sorted(maps.Keys(files))

	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	if _, err := root.Stat(configName); err == nil && !force {
		return nil, fmt.Errorf("%s already exists, so this project is already set up (--force starts over)", configName)
	}
	var conflicts []string
	for _, name := range names {
		existing, err := root.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		existing = withLF(existing)
		if !bytes.Equal(existing, files[name]) {
			conflicts = append(conflicts, name)
		}
		if name == "AGENTS.md" {
			_, notes, marked := bytes.Cut(existing, []byte(notesMarker))
			if !marked { // not written by ply, so all of it is the project's
				notes = existing
			}
			files[name] = append(files[name], notes...)
		}
	}
	if len(conflicts) > 0 && !force {
		return nil, fmt.Errorf("these files already exist (--force replaces them):\n  %s", strings.Join(conflicts, "\n  "))
	}

	for _, name := range names {
		if err := root.MkdirAll(path.Dir(name), 0o755); err != nil {
			return nil, err
		}
		if err := root.WriteFile(name, files[name], 0o644); err != nil {
			return nil, err
		}
	}
	return names, nil
}
