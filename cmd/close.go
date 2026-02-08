package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/username/gh-bulk-pr-manager/internal/api"
	"github.com/username/gh-bulk-pr-manager/internal/filter"
	"github.com/username/gh-bulk-pr-manager/internal/processor"
)

var (
	closeComment string
	forceClose   bool
)

// CloseCmd represents the close command
var CloseCmd = &cobra.Command{
	Use:   "close",
	Short: "Close multiple Pull Requests in bulk",
	Long: `Identify and close a batch of Pull Requests based on filters. 
A comment is automatically added to justify the closure.`,
	Example: `  gh-bulk-pr close --filters "label:stale" --comment "Cleaning up old PRs"
  gh-bulk-pr close --filters "author:bot-user" --force`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		// 1. Environment Validation
		repoPath := viper.GetString("repo")
		if repoPath == "" {
			return fmt.Errorf("repository is required. Use --repo or set GITHUB_REPOSITORY")
		}

		// 2. Client Initialization
		client, err := api.NewClient(ctx, viper.GetString("token"), repoPath)
		if err != nil {
			return fmt.Errorf("failed to initialize GitHub client: %w", err)
		}

		// 3. Filters Parsing
		filters, err := filter.Parse(filterString)
		if err != nil {
			return fmt.Errorf("invalid filter syntax: %w", err)
		}

		// 4. Fetching PRs
		fmt.Printf("🛰️  Scanning [%s] for PRs to close...\n", repoPath)
		prs, err := client.ListPRs(ctx, filters)
		if err != nil {
			return fmt.Errorf("failed to fetch PRs: %w", err)
		}

		if len(prs) == 0 {
			fmt.Println("✨ No PRs found matching the criteria.")
			return nil
		}

		// 5. Display candidate list
		fmt.Printf("\n📋 Found %d candidate(s) for closure:\n", len(prs))
		fmt.Println(strings.Repeat("-", 60))
		for _, pr := range prs {
			fmt.Printf("  #%-6d | %-40s | @%s\n", pr.Number, truncate(pr.Title, 40), pr.Author)
		}
		fmt.Println(strings.Repeat("-", 60))

		// 6. Handle Dry Run
		if viper.GetBool("dry_run") {
			fmt.Printf("\n⚠️  DRY RUN: Would have closed %d PR(s) with comment: \"%s\"\n", len(prs), closeComment)
			return nil
		}

		// 7. Confirmation (Corrected fmt.Printf mismatch)
		if !forceClose {
			msg := fmt.Sprintf("❗ Are you sure you want to CLOSE these %d PR(s)?", len(prs))
			if !confirmAction(msg) {
				fmt.Println("❌ Operation cancelled.")
				return nil
			}
		}

		// 8. Execution
		executor := processor.NewSafeExecutor(client, false)
		fmt.Printf("\n🚀 Closing %d PRs...\n", len(prs))

		results := executor.ClosePRs(ctx, prs, closeComment)

		// 9. Final Report
		printResults(results)
		return nil
	},
}

// Helper: Truncate long strings for clean table display
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func init() {
	// filterString is defined in root.go
	CloseCmd.Flags().StringVarP(&filterString, "filters", "f", "state:open", "Filter criteria")
	CloseCmd.Flags().StringVarP(&closeComment, "comment", "m", "Closed via gh-bulk-pr-manager", "Reason for closing")
	CloseCmd.Flags().BoolVar(&forceClose, "force", false, "Skip confirmation prompt")
}
