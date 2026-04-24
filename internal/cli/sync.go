package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newSyncCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Clone repositories and create directories per config",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("sync: not yet implemented")
			return nil
		},
	}
	cmd.Flags().BoolP("dry-run", "d", false, "make no changes; only print what would happen")
	return cmd
}
