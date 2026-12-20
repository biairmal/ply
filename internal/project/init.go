package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Init sets up the project in dir and returns what it changed. It changes nothing when a file that it
// would write already exists with other content, unless force is set. Even then it keeps the text in AGENTS.md.
func Init(dir string, fsys fs.FS, cfg Config, version string, force bool) ([]string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	_, err = root.Stat(configName)
	if err == nil && !force {
		return nil, fmt.Errorf("%s already exists, so this project is already set up: run ply render (--force starts over)",
			configName)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return apply(root, fsys, cfg, version, map[string][]byte{configName: cfg.file()}, force)
}

// Render brings the generated files in dir in line with .ply.yml and returns what it changed. It changes
// nothing when that would lose a hand edit, unless force is set.
func Render(dir string, fsys fs.FS, version string, force bool) ([]string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	cfg, err := readConfig(root.FS())
	if err != nil {
		return nil, err
	}
	return apply(root, fsys, cfg, version, nil, force)
}
