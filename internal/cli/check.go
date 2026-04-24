package cli

import (
	"context"
	"fmt"

	"github.com/piatrou/pcli/internal/runner"
	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check for uncommitted changes",
		RunE: func(cmd *cobra.Command, args []string) error {
			quiet, _ := cmd.Flags().GetBool("quiet")
			rc, err := runner.New(appState.cfg, "", appState.params)
			if err != nil {
				return err
			}
			for _, p := range rc.Projects {
				dirty, err := runner.CheckProject(context.Background(), rc, p)
				if err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", err)
					continue
				}
				if dirty {
					if quiet {
						fmt.Println(p.Path)
					} else {
						fmt.Printf("%s  %s\n", p.Name, p.Path)
					}
				}
			}
			return nil
		},
	}
	cmd.Flags().BoolP("quiet", "q", false, "print only project paths")
	return cmd
}
