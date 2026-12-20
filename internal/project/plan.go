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

	"github.com/aymanbagabas/go-udiff"
)

// Plan is what has to change in a project to match its .ply.yml and the standards in this ply.
type Plan struct {
	From, To string // the ply version that last wrote the files, and the running one
	Changes  []Change
	// HandEdits names the changed files whose current content ply did not write.
	HandEdits []string

	dir      string
	outdated bool              // the standards differ from the ones that the project has
	had      map[string]string // hashes of the files that ply last wrote
}

// Change is one file to add, change or remove.
type Change struct {
	Name string
	old  []byte // nil when the file does not exist yet
	new  []byte // nil when the file is to be removed
}

func (c Change) String() string {
	switch {
	case c.old == nil:
		return "added " + c.Name
	case c.new == nil:
		return "removed " + c.Name
	default:
		return "changed " + c.Name
	}
}

// Diff returns the change as a unified diff.
func (c Change) Diff() string {
	from, to := "a/"+c.Name, "b/"+c.Name
	if c.old == nil {
		from = "/dev/null"
	}
	if c.new == nil {
		to = "/dev/null"
	}
	return udiff.Unified(from, to, string(withLF(c.old)), string(c.new))
}

// NewPlan compares the project in dir with what ply would generate now. It changes nothing.
func NewPlan(dir string, fsys fs.FS, version string) (*Plan, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()

	cfg, err := readConfig(root.FS())
	if err != nil {
		return nil, err
	}
	return newPlan(root, fsys, cfg, version, nil)
}

// newPlan also plans to write extra, which are files that the project owns.
func newPlan(root *os.Root, fsys fs.FS, cfg Config, version string, extra map[string][]byte) (*Plan, error) {
	local, err := fs.Sub(root.FS(), localDir)
	if err != nil {
		return nil, err
	}
	files, err := Compose(fsys, local, cfg, version)
	if err != nil {
		return nil, err
	}
	now, err := parseLock(files[lockName])
	if err != nil {
		return nil, err
	}
	before, err := readLock(root.FS())
	if err != nil {
		return nil, err
	}
	plan := &Plan{From: before.Ply, To: version, dir: root.Name(), outdated: before.outdated(now), had: before.Files}

	maps.Copy(files, extra)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		content := files[name]
		old, err := root.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) {
			plan.Changes = append(plan.Changes, Change{Name: name, new: content})
			continue
		}
		if err != nil {
			return nil, err
		}
		generated := withLF(old)
		if name == "AGENTS.md" {
			var notes []byte
			generated, notes = splitNotes(generated)
			content = append(content, notes...)
		}
		if bytes.Equal(withLF(old), content) {
			continue
		}
		plan.Changes = append(plan.Changes, Change{Name: name, old: old, new: content})
		if name != lockName && contentHash(generated) != before.Files[name] {
			plan.HandEdits = append(plan.HandEdits, name)
		}
	}

	// Files that ply once wrote and no longer generates.
	for _, name := range slices.Sorted(maps.Keys(before.Files)) {
		if _, ok := files[name]; ok || cfg.replaces(name) {
			continue
		}
		old, err := root.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		plan.Changes = append(plan.Changes, Change{Name: name, old: old})
		if contentHash(old) != before.Files[name] {
			plan.HandEdits = append(plan.HandEdits, name)
		}
	}
	return plan, nil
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

// Write makes the planned changes. It changes nothing when a hand edit would be lost, unless force is set,
// or when a file is no longer what the plan was made from.
func (p *Plan) Write(force bool) error {
	if len(p.HandEdits) > 0 && !force {
		return fmt.Errorf("these files are not as ply wrote them. Move your changes to %s, %s or the notes in AGENTS.md, "+
			"or use --force to lose them:\n  %s", configName, localDir, strings.Join(p.HandEdits, "\n  "))
	}
	root, err := os.OpenRoot(p.dir)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()

	for _, change := range p.Changes {
		current, err := root.ReadFile(change.Name)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if !bytes.Equal(current, change.old) || (err == nil) != (change.old != nil) {
			return fmt.Errorf("%s changed in the meantime: run the command again", change.Name)
		}
	}

	// The lock goes last, so that a write that stops halfway can be run again.
	var lock []Change
	for _, change := range p.Changes {
		if change.Name == lockName {
			lock = append(lock, change)
			continue
		}
		if err := change.write(root); err != nil {
			return err
		}
	}
	for _, change := range lock {
		if err := change.write(root); err != nil {
			return err
		}
	}
	return nil
}

func (c Change) write(root *os.Root) error {
	if c.new == nil {
		return root.Remove(c.Name)
	}
	if err := root.MkdirAll(path.Dir(c.Name), 0o755); err != nil {
		return err
	}
	return root.WriteFile(c.Name, c.new, 0o644)
}
