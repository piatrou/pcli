package cli

import (
	"context"
	"fmt"

	"github.com/piatrou/pcli/internal/runner"
	"github.com/spf13/cobra"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update repositories to latest commit",
		RunE: func(cmd *cobra.Command, args []string) error {
			dryRun, _ := cmd.Flags().GetBool("dry-run")
			appState.params.DryRun = dryRun

			rc, err := runner.New(appState.cfg, "", appState.params)
			if err != nil {
				return err
			}

			var updated []runner.UpdateResult
			var skipped []runner.UpdateResult
			var errs []error

			for _, p := range rc.Projects {
				result, err := runner.UpdateProject(context.Background(), rc, p)
				if err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", p.Name, err))
					continue
				}
				if result.Skipped {
					skipped = append(skipped, result)
				} else {
					updated = append(updated, result)
				}
			}

			if len(updated) > 0 {
				fmt.Println("Updated:")
				for _, r := range updated {
					fmt.Printf("  %-40s  [%s]\n", r.Name, r.Branch)
				}
			}
			if len(skipped) > 0 {
				fmt.Println("Skipped:")
				for _, r := range skipped {
					fmt.Printf("  %-40s  (%s)\n", r.Name, r.SkipReason)
				}
			}

			return joinErrs(errs)
		},
	}
	cmd.Flags().BoolP("dry-run", "d", false, "make no changes; only print what would happen")
	return cmd
}
