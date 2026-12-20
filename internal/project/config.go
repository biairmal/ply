package project

import "strings"

const configName = ".ply.yml"

// Config is the project's .ply.yml.
type Config struct {
	Stacks    []string `yaml:"stacks"`
	Providers []string `yaml:"providers"`
}

// file returns a new .ply.yml. Unlike the generated files, the project owns it.
func (c Config) file() []byte {
	return []byte(`# How ply sets up this project. This file is yours to edit.
stacks: [` + strings.Join(c.Stacks, ", ") + `]
providers: [` + strings.Join(c.Providers, ", ") + `]

# Changes to the standards. Each one needs a reason. ply does not apply them yet.
# overrides:
#   - set: coverage_min
#     to: 60
#     reason: The legacy importer has no tests yet.
overrides: []
`)
}
