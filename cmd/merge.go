package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/username/gh-bulk-pr-manager/internal/api"
	"github.com/username/gh-bulk-pr-manager/internal/filter"
	"github.com/username/gh-bulk-pr-manager/internal/processor"
	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

var (
	mergeStrategy string
	mergeMessage  string
)

// MergeCmd represents the merge command
var MergeCmd = &cobra.Command{
	Use:   "merge",
	Short: "Merge multiple PRs in bulk",
	Long: `Fetch and merge a batch of Pull Requests based on filters.
Supported strategies: merge, squash, rebase.`,
	Example: `  gh-bulk-pr merge --filters "label:ready" --strategy squash
  gh-bulk-pr merge --filters "base:develop" --message "Chore: bulk merge"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		// 1. Client Initialization
		repoPath := viper.GetString("repo")
		client, err := api.NewClient(ctx, viper.GetString("token"), repoPath)
		if err != nil {
			return fmt.Errorf("failed to initialize GitHub client: %w", err)
		}

		// 2. Validate merge strategy
		validStrategies := map[string]bool{"merge": true, "squash": true, "rebase": true}
		strategy := strings.ToLower(mergeStrategy)
		if !validStrategies[strategy] {
			return fmt.Errorf("invalid merge strategy: %s (choose merge, squash, or rebase)", mergeStrategy)
		}

		// 3. Parse filters (filterString is inherited from root.go)
		fmt.Printf("🔍 Parsing filters: %s\n", filterString)
		filters, err := filter.Parse(filterString)
		if err != nil {
			return fmt.Errorf("invalid filter syntax: %w", err)
		}

		// 4. Fetch PRs
		fmt.Println("🛰️  Fetching matching Pull Requests...")
		prs, err := client.ListPRs(ctx, filters)
		if err != nil {
			return fmt.Errorf("failed to fetch PRs: %w", err)
		}

		if len(prs) == 0 {
			fmt.Println("✨ No PRs found matching the criteria.")
			return nil
		}

		// 5. Display preview
		fmt.Printf("\n📋 Found %d PR(s) to merge:\n", len(prs))
		for _, pr := range prs {
			fmt.Printf("  #%-5d %-50s [%s]\n", pr.Number, pr.Title, pr.Author)
		}

		// 6. Check for Dry Run
		if viper.GetBool("dry_run") {
			fmt.Println("\n⚠️  DRY RUN: No changes will be applied to GitHub.")
			return nil
		}

		// 7. User Confirmation (Using shared function from root.go)
		msg := fmt.Sprintf("Confirm merging %d PR(s) using '%s'?", len(prs), strategy)
		if !confirmAction(msg) {
			fmt.Println("❌ Operation aborted by user.")
			return nil
		}

		// 8. Execution
		executor := processor.NewSafeExecutor(client, viper.GetBool("interactive"))
		config := types.MergeConfig{
			Strategy: strategy,
			Message:  mergeMessage,
		}

		fmt.Printf("\n🚀 Processing batch merge using '%s' strategy...\n", strategy)
		results := executor.MergePRs(ctx, prs, config)

		// 9. Display final results (Using shared function from root.go)
		printResults(results)
		return nil
	},
}

func init() {
	// Attaching flags to MergeCmd
	MergeCmd.Flags().StringVarP(&filterString, "filters", "f", "state:open", "Filter criteria (e.g., 'label:bug,base:main')")
	MergeCmd.Flags().StringVar(&mergeStrategy, "strategy", "merge", "Merge strategy: merge, squash, or rebase")
	MergeCmd.Flags().StringVar(&mergeMessage, "message", "", "Optional: custom merge commit message")
}
