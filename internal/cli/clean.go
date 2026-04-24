package cli

import (
	"context"
	"fmt"

	"github.com/piatrou/pcli/internal/runner"
	"github.com/spf13/cobra"
)

func newCleanCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clean",
		Short: "Remove temporary files and directories",
		RunE: func(cmd *cobra.Command, args []string) error {
			dryRun, _ := cmd.Flags().GetBool("dry-run")
			safe, _ := cmd.Flags().GetBool("safe")
			appState.params.DryRun = dryRun
			appState.params.Safe = safe

			rc, err := runner.New(appState.cfg, "", appState.params)
			if err != nil {
				return err
			}
			var errs []error
			for _, p := range rc.Projects {
				if err := runner.CleanProject(context.Background(), rc, p); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", p.Name, err))
				}
			}
			return joinErrs(errs)
		},
	}
	cmd.Flags().BoolP("dry-run", "d", false, "make no changes; only print what would be removed")
	cmd.Flags().BoolP("safe", "s", false, "ask for confirmation before each deletion")
	return cmd
}
