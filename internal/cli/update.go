package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update repositories to latest commit",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("update: not yet implemented")
			return nil
		},
	}
	cmd.Flags().BoolP("dry-run", "d", false, "make no changes; only print what would happen")
	return cmd
}
