package cli

import (
	"context"
	"fmt"

	"github.com/piatrou/pcli/internal/runner"
	"github.com/spf13/cobra"
)

func newSyncCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Clone repositories and create directories per config",
		RunE: func(cmd *cobra.Command, args []string) error {
			dryRun, _ := cmd.Flags().GetBool("dry-run")
			appState.params.DryRun = dryRun

			rc, err := runner.New(appState.cfg, "", appState.params)
			if err != nil {
				return err
			}

			var errs []error
			for _, p := range rc.Projects {
				if err := runner.SyncProject(context.Background(), rc, p); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", p.Name, err))
				}
			}
			return joinErrs(errs)
		},
	}
	cmd.Flags().BoolP("dry-run", "d", false, "make no changes; only print what would happen")
	return cmd
}

func joinErrs(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	msg := ""
	for _, e := range errs {
		msg += "\n  " + e.Error()
	}
	return fmt.Errorf("errors:%s", msg)
}
