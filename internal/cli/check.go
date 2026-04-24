package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Check for uncommitted changes",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("check: not yet implemented")
			return nil
		},
	}
	cmd.Flags().BoolP("quiet", "q", false, "print only project paths")
	return cmd
}
