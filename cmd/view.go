package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/username/gh-bulk-pr-manager/internal/api"
	"github.com/username/gh-bulk-pr-manager/internal/ui"
)

// ViewCmd must be exported (Capital V) to be seen by root.go
var ViewCmd = &cobra.Command{
	Use:   "view [PR_NUMBER]",
	Short: "View details of a specific Pull Request",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		// Priority: Check Viper (which includes flags + env + config)
		repoPath := viper.GetString("repo")
		token := viper.GetString("token")

		client, err := api.NewClient(ctx, token, repoPath)
		if err != nil {
			return fmt.Errorf("failed to initialize GitHub client: %w", err)
		}

		prNumber := args[0]
		fmt.Printf("🔍 Fetching PR #%s from %s...\n", prNumber, repoPath)

		pr, err := client.GetPR(ctx, prNumber)
		if err != nil {
			return fmt.Errorf("failed to get PR #%s: %w", prNumber, err)
		}

		// Display details using the UI package
		ui.PrintPRDetails(pr)
		return nil
	},
}

func init() {
	// We don't call rootCmd.AddCommand(ViewCmd) here to avoid circular dependencies
	// if root.go already imports this package.
}
