package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff [commit1] [commit2]",
	Short: "Show differences between two commits",
	Long:  "Show semantic and binary differences between two flow commits",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		commit1 := args[0]
		commit2 := args[1]
		fmt.Printf("Showing differences between %s and %s\n", commit1, commit2)
		// TODO: Implement diff functionality
		return nil
	},
}
