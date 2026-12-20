package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/biairmal/ply/internal/project"
	"github.com/biairmal/ply/standards"
)

func newRenderCmd(info BuildInfo) *cobra.Command {
	var (
		dir   string
		force bool
	)
	cmd := &cobra.Command{
		Use:   "render",
		Short: "Regenerate a project's files from its .ply.yml",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			changes, err := project.Render(dir, standards.FS, info.Version, force)
			if err != nil {
				return err
			}
			if len(changes) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "Nothing to change.")
				return err
			}
			for _, change := range changes {
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), change); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "project folder")
	cmd.Flags().BoolVar(&force, "force", false, "lose hand edits to generated files, except the notes in AGENTS.md")
	return cmd
}
