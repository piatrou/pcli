package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <git_url>",
		Short: "Add a project to the config and clone it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("add: not yet implemented")
			return nil
		},
	}
	cmd.Flags().StringP("name", "n", "", "project name or path (e.g. path/to/project)")
	cmd.Flags().BoolP("no-clone", "N", false, "only add to config, do not clone")
	return cmd
}
