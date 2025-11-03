package cli

import (
	"context"

	"github.com/gitflow/gitflow/pkg/capture"
	"github.com/gitflow/gitflow/pkg/storage"
	"github.com/spf13/cobra"
)

var (
	filter string
)

var captureCmd = &cobra.Command{
	Use:   "capture [interface]",
	Short: "Start capturing packets on specified interface",
	Long:  "Start capturing packets on specified network interface with optional filters",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		interfaceName := args[0]

		// Initialize repository
		repo := storage.NewRepository(".gitflow")

		// Create capture instance
		capturer := capture.NewCapture(interfaceName, filter, repo)

		// Start capture
		ctx := context.Background()
		return capturer.Start(ctx)
	},
}

func init() {
	captureCmd.Flags().StringVar(&filter, "filter", "", "BPF filter for packet capture")
}
