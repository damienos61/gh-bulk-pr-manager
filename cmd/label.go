package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/username/gh-bulk-pr-manager/internal/api"
	"github.com/username/gh-bulk-pr-manager/internal/filter"
	"github.com/username/gh-bulk-pr-manager/internal/processor"
	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

var (
	labelsAdd    string
	labelsRemove string
	labelsSet    string
)

// LabelCmd represents the label command
var LabelCmd = &cobra.Command{
	Use:   "label",
	Short: "Add, remove, or set labels on multiple PRs in bulk",
	Long: `Bulk manage labels for Pull Requests. 
Powerfully filter PRs and apply label changes. 
Note: --set cannot be used with --add or --remove as it overrides everything.`,
	Example: `  gh-bulk-pr label --add "bug,urgent" --filters "state:open"
  gh-bulk-pr label --remove "stale" --filters "label:stale"
  gh-bulk-pr label --set "v1" --filters "base:release-v1"`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		// 1. Logic Validation: Prevent conflicting flags
		if labelsSet != "" && (labelsAdd != "" || labelsRemove != "") {
			return fmt.Errorf("conflict: cannot use --set with --add or --remove flags")
		}
		if labelsSet == "" && labelsAdd == "" && labelsRemove == "" {
			return fmt.Errorf("must specify at least one action: --add, --remove, or --set")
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
		filters, err := filter.Parse(filterString)
		if err != nil {
			return fmt.Errorf("invalid filter syntax: %w", err)
		}

		fmt.Printf("🛰️  Scanning [%s] for PRs to label...\n", repoPath)
		prs, err := client.ListPRs(ctx, filters)
		if err != nil {
			return fmt.Errorf("failed to fetch PRs: %w", err)
		}

		if len(prs) == 0 {
			fmt.Println("✨ No PRs found matching the criteria.")
			return nil
		}

		// 4. Label Processing
		labelConfig := types.LabelConfig{
			Add:    splitAndTrim(labelsAdd),
			Remove: splitAndTrim(labelsRemove),
			Set:    splitAndTrim(labelsSet),
		}

		// 5. Operation Preview
		fmt.Printf("\n📋 Found %d PR(s) to update:\n", len(prs))
		if len(labelConfig.Set) > 0 {
			fmt.Printf("  🔄 ACTION: OVERWRITE with labels: %v\n", labelConfig.Set)
		} else {
			if len(labelConfig.Add) > 0 {
				fmt.Printf("  ➕ ACTION: ADD labels: %v\n", labelConfig.Add)
			}
			if len(labelConfig.Remove) > 0 {
				fmt.Printf("  ➖ ACTION: REMOVE labels: %v\n", labelConfig.Remove)
			}
		}

		// 6. Dry Run Check
		if viper.GetBool("dry_run") {
			fmt.Println("\n⚠️  DRY RUN: No changes will be applied to GitHub.")
			return nil
		}

		// 7. Interactive Confirmation
		if !confirmAction(fmt.Sprintf("\n❓ Apply these label changes to %d PR(s)?", len(prs))) {
			fmt.Println("❌ Operation aborted.")
			return nil
		}

		// 8. Execution
		executor := processor.NewSafeExecutor(client, false)
		fmt.Println("\n🚀 Updating labels on GitHub...")
		results := executor.LabelPRs(ctx, prs, labelConfig)

		// 9. Summary Report
		printResults(results)
		return nil
	},
}

func init() {
	LabelCmd.Flags().StringVarP(&filterString, "filters", "f", "state:open", "Filter criteria")
	LabelCmd.Flags().StringVar(&labelsAdd, "add", "", "Labels to add (comma-separated)")
	LabelCmd.Flags().StringVar(&labelsRemove, "remove", "", "Labels to remove (comma-separated)")
	LabelCmd.Flags().StringVar(&labelsSet, "set", "", "Labels to set (overrides existing)")
}
