package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newCleanCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "clean",
		Short: "Remove temporary files and directories",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("clean: not yet implemented")
			return nil
		},
	}
	cmd.Flags().BoolP("dry-run", "d", false, "make no changes; only print what would be removed")
	cmd.Flags().BoolP("safe", "s", false, "ask for confirmation before each deletion")
	return cmd
}
