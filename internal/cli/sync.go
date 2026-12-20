package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/biairmal/ply/internal/project"
	"github.com/biairmal/ply/standards"
)

func newSyncCmd(info BuildInfo) *cobra.Command {
	var (
		dir              string
		stat, yes, force bool
	)
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Show what this ply's standards would change in a project, then apply it",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			plan, err := project.NewPlan(dir, standards.FS, info.Version)
			if err != nil {
				return err
			}
			if len(plan.Changes) == 0 {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "Nothing to change.")
				return err
			}
			if _, err := io.WriteString(cmd.OutOrStdout(), preview(plan, stat)); err != nil {
				return err
			}
			if !yes {
				ok, err := confirm(cmd)
				if err != nil || !ok {
					return err
				}
			}
			if err := plan.Write(force); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Updated %d files.\n", len(plan.Changes))
			return err
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "project folder")
	cmd.Flags().BoolVar(&stat, "stat", false, "list the files instead of showing the diff")
	cmd.Flags().BoolVar(&yes, "yes", false, "apply without asking")
	cmd.Flags().BoolVar(&force, "force", false, "lose hand edits to generated files, except the notes in AGENTS.md")
	return cmd
}

func preview(plan *project.Plan, stat bool) string {
	var out strings.Builder
	if !stat {
		for _, change := range plan.Changes {
			if change.Name != ".ply.lock" { // only hashes
				out.WriteString(change.Diff())
			}
		}
		out.WriteString("\n")
	}
	fmt.Fprintf(&out, "ply %s -> %s\n", plan.From, plan.To)
	for _, change := range plan.Changes {
		fmt.Fprintf(&out, "  %s\n", change)
	}
	if len(plan.HandEdits) > 0 {
		fmt.Fprintf(&out, "Edited by hand, so this needs --force: %s\n", strings.Join(plan.HandEdits, ", "))
	}
	return out.String()
}

// confirm asks on the terminal. Without anybody to answer, such as in CI, it is an error.
func confirm(cmd *cobra.Command) (bool, error) {
	if _, err := fmt.Fprint(cmd.OutOrStdout(), "Apply these changes? [y/N] "); err != nil {
		return false, err
	}
	answer, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if errors.Is(err, io.EOF) && answer == "" {
		return false, errors.New("nothing changed, because nobody answered: use --yes to apply without asking")
	}
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", nil
}
