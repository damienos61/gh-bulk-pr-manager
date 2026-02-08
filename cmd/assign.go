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
	assignTo    string
	reviewers   string
	clearAssign bool
)

// AssignCmd represents the assign command
var AssignCmd = &cobra.Command{
	Use:   "assign",
	Short: "Assign PRs and request reviews in bulk",
	Long: `Bulk manage assignees and review requests for Pull Requests.
Supports filtering and dry-run mode for safety.`,
	Example: "  gh-bulk-pr assign --to username --filters 'label:bug,author:me'\n  gh-bulk-pr assign --reviewers boss1,boss2 --clear",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		// 1. Validation
		if assignTo == "" && reviewers == "" && !clearAssign {
			return fmt.Errorf("must specify at least one action: --to, --reviewers, or --clear")
		}

		// 2. Client Initialization
		repoPath := viper.GetString("repo")
		if repoPath == "" {
			return fmt.Errorf("repository is required. Use --repo or set GITHUB_REPOSITORY")
		}

		client, err := api.NewClient(ctx, viper.GetString("token"), repoPath)
		if err != nil {
			return fmt.Errorf("failed to initialize GitHub client: %w", err)
		}

		// 3. Filtering
		// filterString est maintenant défini dans root.go
		filters, err := filter.Parse(filterString)
		if err != nil {
			return fmt.Errorf("invalid filter syntax: %w", err)
		}

		fmt.Printf("🛰️  Searching for PRs in [%s] with filters: %s...\n", repoPath, filterString)
		prs, err := client.ListPRs(ctx, filters)
		if err != nil {
			return fmt.Errorf("failed to fetch PRs: %w", err)
		}

		if len(prs) == 0 {
			fmt.Println("✨ No PRs found matching the criteria.")
			return nil
		}

		// 4. Configuration Setup
		// splitAndTrim est maintenant défini dans root.go
		config := types.AssignConfig{
			Assignees:  splitAndTrim(assignTo),
			Reviewers:  splitAndTrim(reviewers),
			ClearFirst: clearAssign,
		}

		// 5. User Preview
		fmt.Printf("\n📋 Target: %d PR(s)\n", len(prs))
		if config.ClearFirst {
			fmt.Println("  🗑️  Action: CLEAR existing assignees")
		}
		if len(config.Assignees) > 0 {
			fmt.Printf("  👤 Assign to: %s\n", strings.Join(config.Assignees, ", "))
		}
		if len(config.Reviewers) > 0 {
			fmt.Printf("  🔍 Request review from: %s\n", strings.Join(config.Reviewers, ", "))
		}

		// 6. Safety Checks
		if viper.GetBool("dry_run") {
			fmt.Println("\n⚠️  DRY RUN: No changes will be applied to GitHub.")
			return nil
		}

		// confirmAction est maintenant défini dans root.go
		if !confirmAction(fmt.Sprintf("\n❓ Do you want to proceed with updating %d PR(s)?", len(prs))) {
			fmt.Println("❌ Operation aborted.")
			return nil
		}

		// 7. Execution
		executor := processor.NewSafeExecutor(client, false)
		fmt.Println("\n🚀 Processing updates...")
		results := executor.AssignPRs(ctx, prs, config)

		// 8. Final Report
		// printResults est maintenant défini dans root.go
		printResults(results)
		return nil
	},
}

func init() {
	// filterString est géré globalement ou via ce flag,
	// mais la variable elle-même vit dans root.go
	AssignCmd.Flags().StringVarP(&filterString, "filters", "f", "state:open", "Filter criteria (e.g., 'label:bug')")
	AssignCmd.Flags().StringVar(&assignTo, "to", "", "Users to assign (comma-separated)")
	AssignCmd.Flags().StringVar(&reviewers, "reviewers", "", "Reviewers to request (comma-separated)")
	AssignCmd.Flags().BoolVar(&clearAssign, "clear", false, "Clear existing assignees first")
}
