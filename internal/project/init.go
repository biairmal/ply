package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// Init sets up the project in dir and returns what it changed. It changes nothing when a file that it
// would write already exists with other content, unless force is set. Even then it keeps the text in AGENTS.md.
func Init(dir string, fsys fs.FS, cfg Config, version string, force bool) ([]Change, error) {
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
	plan, err := newPlan(root, fsys, cfg, version, map[string][]byte{configName: cfg.file()})
	if err != nil {
		return nil, err
	}
	return plan.Changes, plan.Write(force)
}

// Render applies a changed .ply.yml or .ply/local to the generated files and returns what it changed. It
// keeps to the standards that the project has: moving to newer ones is for sync, which shows them first.
func Render(dir string, fsys fs.FS, version string, force bool) ([]Change, error) {
	plan, err := NewPlan(dir, fsys, version)
	if err != nil {
		return nil, err
	}
	if plan.outdated {
		return nil, fmt.Errorf("this project has the standards of ply %s, and this ply (%s) has others: "+
			"run ply sync to see and apply the difference", plan.From, plan.To)
	}
	return plan.Changes, plan.Write(force)
}
