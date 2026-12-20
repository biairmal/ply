package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/biairmal/ply/internal/project"
	"github.com/biairmal/ply/standards"
)

func newInitCmd(info BuildInfo) *cobra.Command {
	var (
		cfg   project.Config
		dir   string
		force bool
	)
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Set up the standards in a project",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			written, err := project.Init(dir, standards.FS, cfg, info.Version, force)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), `Wrote %d files for %s, with %s.

Next, in the project folder:
  git init                    (if it is not a git repository yet)
  mise trust
  mise install
  mise x -- lefthook install
  mise x -- task verify
`, len(written), strings.Join(cfg.Stacks, ", "), strings.Join(cfg.Providers, " and "))
			return err
		},
	}
	cmd.Flags().StringSliceVar(&cfg.Stacks, "stack", nil, "stacks the project uses, such as go")
	cmd.Flags().StringSliceVar(&cfg.Providers, "providers", []string{"claude", "codex"}, "AI tools to set up")
	cmd.Flags().StringVar(&dir, "dir", ".", "project folder")
	cmd.Flags().BoolVar(&force, "force", false, "replace existing files, but keep your own text in AGENTS.md")
	if err := cmd.MarkFlagRequired("stack"); err != nil {
		panic(err) // only when the flag above is renamed
	}
	return cmd
}
