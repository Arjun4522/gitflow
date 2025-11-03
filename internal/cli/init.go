package cli

import (
	"fmt"
	"os"

	"github.com/gitflow/gitflow/pkg/storage"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init [repository-name]",
	Short: "Initialize a new flow repository",
	Long:  "Initialize a new flow repository in the specified directory",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		repoName := args[0]
		fmt.Printf("Initializing flow repository: %s\n", repoName)

		// Create repository directory
		if err := os.MkdirAll(repoName, 0755); err != nil {
			return fmt.Errorf("failed to create repository directory: %w", err)
		}

		// Change to repository directory
		if err := os.Chdir(repoName); err != nil {
			return fmt.Errorf("failed to change to repository directory: %w", err)
		}

		// Initialize the GitFlow repository
		repo := storage.NewRepository(".gitflow")
		if err := repo.Init(); err != nil {
			return fmt.Errorf("failed to initialize repository: %w", err)
		}

		fmt.Printf("Initialized empty GitFlow repository in %s/.gitflow\n", repoName)
		return nil
	},
}
