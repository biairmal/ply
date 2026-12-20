package project

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"go.yaml.in/yaml/v3"
)

const configName = ".ply.yml"

// Config is the project's .ply.yml.
type Config struct {
	Stacks    []string   `yaml:"stacks"`
	Providers []string   `yaml:"providers"`
	Overrides []Override `yaml:"overrides"`
}

// Override is one change that the project makes to the standards. Exactly one of Set, Add, Merge and
// Replace names what changes.
type Override struct {
	// Set changes a setting to To: coverage_min, tools.<name>, sast_baseline or secrets_baseline.
	Set string `yaml:"set"`
	To  string `yaml:"to"`
	// Add makes `task verify` also run a task from .ply/local/Taskfile.yml.
	Add string `yaml:"add"`
	// Merge puts With into a generated YAML or JSON file. Lists grow, and other values are replaced.
	Merge string         `yaml:"merge"`
	With  map[string]any `yaml:"with"`
	// Replace makes ply leave a file or folder to the project.
	Replace string `yaml:"replace"`
	// Reason says why the project differs. It is required.
	Reason string `yaml:"reason"`
}

// file returns a new .ply.yml. Unlike the generated files, the project owns it.
func (c Config) file() []byte {
	return []byte(`# How ply sets up this project. This file is yours to edit. Run ply render after a change.
stacks: [` + strings.Join(c.Stacks, ", ") + `]
providers: [` + strings.Join(c.Providers, ", ") + `]

# Changes to the standards. Each one needs a reason. For example:
# overrides:
#   - set: coverage_min
#     to: 60
#     reason: The legacy importer has no tests yet.
overrides: []
`)
}

func readConfig(project fs.FS) (Config, error) {
	data, err := fs.ReadFile(project, configName)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("no %s here: run ply init first", configName)
	}
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("%s: %w", configName, err)
	}
	return cfg, nil
}
