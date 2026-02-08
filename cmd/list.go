package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/username/gh-bulk-pr-manager/internal/api"
	"github.com/username/gh-bulk-pr-manager/internal/filter"
	"github.com/username/gh-bulk-pr-manager/internal/ui"
	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

var (
	outputFormat string
	limit        int
)

// ListCmd represents the list command
var ListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Pull Requests with advanced filters and formats",
	Long: `Fetch and display Pull Requests from a repository.
Supports multiple output formats for integration with other tools (jq, Excel, etc.).`,
	Example: `  gh-bulk-pr list --repo golang/go --filters "state:open,label:waiting-for-author"
  gh-bulk-pr list -o json --limit 10
  gh-bulk-pr list --interactive`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		// 1. Repo Validation
		repoPath := viper.GetString("repo")
		if repoPath == "" {
			return fmt.Errorf("repository is required. Use --repo or set GITHUB_REPOSITORY")
		}

		// 2. Client Initialization
		client, err := api.NewClient(ctx, viper.GetString("token"), repoPath)
		if err != nil {
			return fmt.Errorf("failed to initialize GitHub client: %w", err)
		}

		// 3. Filters Parsing (filterString is inherited from root.go)
		filters, err := filter.Parse(filterString)
		if err != nil {
			return fmt.Errorf("invalid filter syntax: %w", err)
		}

		fmt.Printf("🛰️  Fetching PRs from [%s]...\n", repoPath)
		prs, err := client.ListPRs(ctx, filters)
		if err != nil {
			return fmt.Errorf("failed to fetch PRs: %w", err)
		}

		// 4. Limit results if specified
		if limit > 0 && len(prs) > limit {
			prs = prs[:limit]
		}

		if len(prs) == 0 {
			fmt.Println("✨ No Pull Requests found.")
			return nil
		}

		// 5. Output Management
		if viper.GetBool("interactive") && outputFormat == "table" {
			return ui.ShowInteractiveTable(ctx, prs)
		}

		switch strings.ToLower(outputFormat) {
		case "json":
			return outputJSON(prs)
		case "csv":
			return outputCSV(prs)
		case "table":
			ui.PrintTable(prs)
		default:
			return fmt.Errorf("unsupported output format: %s", outputFormat)
		}

		return nil
	},
}

func init() {
	// Re-using the global filterString but attaching the flag here
	ListCmd.Flags().StringVarP(&filterString, "filters", "f", "state:open", "Filter criteria")
	ListCmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "Output format: table, json, or csv")
	ListCmd.Flags().IntVarP(&limit, "limit", "L", 0, "Limit the number of results (0 = no limit)")

	ListCmd.Flags().BoolP("interactive", "i", false, "Enable interactive TUI mode")
	viper.BindPFlag("interactive", ListCmd.Flags().Lookup("interactive"))
}

// outputJSON prints indented JSON to stdout
func outputJSON(prs []types.PullRequest) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(prs)
}

// outputCSV prints structured CSV to stdout
func outputCSV(prs []types.PullRequest) error {
	writer := csv.NewWriter(os.Stdout)
	defer writer.Flush()

	// Header
	writer.Write([]string{"Number", "Title", "Author", "State", "Labels", "URL"})

	for _, pr := range prs {
		var labelNames []string
		// Ensure types.PullRequest has Labels as a slice of structs with a Name field
		for _, l := range pr.Labels {
			labelNames = append(labelNames, l.Name)
		}

		record := []string{
			strconv.Itoa(pr.Number),
			pr.Title,
			pr.Author,
			pr.State,
			strings.Join(labelNames, "|"),
			pr.HTMLURL, // Ensure HTMLURL field exists in types.PullRequest
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	return nil
}
