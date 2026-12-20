// Package standards embeds the standards that ship with ply. See README.md for the layout.
package standards

import "embed"

// FS holds the core and stacks folders. The all: prefix keeps files whose names start with a dot.
//
//go:embed all:core all:stacks
var FS embed.FS
