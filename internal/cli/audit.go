package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/biairmal/ply/internal/project"
	"github.com/biairmal/ply/standards"
)

func newAuditCmd(info BuildInfo) *cobra.Command {
	var (
		dir    string
		asJSON bool
	)
	cmd := &cobra.Command{
		Use:   "audit",
		Short: "Report where a project differs from the standards (fails on errors, not on warnings)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			report, err := project.Audit(dir, standards.FS, info.Version)
			if err != nil {
				return err
			}
			if asJSON {
				encoder := json.NewEncoder(cmd.OutOrStdout())
				encoder.SetIndent("", "  ")
				err = encoder.Encode(report)
			} else {
				_, err = io.WriteString(cmd.OutOrStdout(), describe(report))
			}
			if err != nil {
				return err
			}
			if len(report.Errors) > 0 {
				return fmt.Errorf("audit found errors: %d", len(report.Errors))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "project folder")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the report as JSON")
	return cmd
}

func describe(report *project.Report) string {
	var out strings.Builder
	out.WriteString("Locked checks\n")
	for _, check := range report.LockedChecks {
		status := "ok   "
		if !check.OK {
			status = "ERROR"
		}
		fmt.Fprintf(&out, "  %s %s\n", status, check.Name)
	}
	section := func(title string, findings []project.Finding) {
		if len(findings) > 0 {
			fmt.Fprintf(&out, "\n%s\n", title)
		}
		for _, f := range findings {
			fmt.Fprintf(&out, "  %s: %s\n", f.Subject, f.Message)
		}
	}
	section("Errors", report.Errors)
	section("Warnings", report.Warnings)
	if len(report.Overrides) > 0 {
		out.WriteString("\nOverrides\n")
	}
	for _, o := range report.Overrides {
		fmt.Fprintf(&out, "  %s: %s\n", o.Change, o.Reason)
	}
	if len(report.Errors)+len(report.Warnings) == 0 {
		out.WriteString("\nNo problems found.\n")
	}
	return out.String()
}
