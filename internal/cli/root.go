// Package cli defines the ply command tree.
package cli

import "github.com/spf13/cobra"

// BuildInfo describes the running binary.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

// NewRootCmd returns the ply root command.
func NewRootCmd(info BuildInfo) *cobra.Command {
	root := &cobra.Command{
		Use:          "ply",
		Short:        "Compose AI-coding standards into your projects",
		SilenceUsage: true,
	}
	root.AddCommand(newVersionCmd(info), newInitCmd(info), newRenderCmd(info), newSyncCmd(info), newAuditCmd(info))
	return root
}
