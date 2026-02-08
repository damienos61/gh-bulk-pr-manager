package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/username/gh-bulk-pr-manager/pkg/types"
)

var (
	// Global flags
	repo         string
	token        string
	dryRun       bool
	interactive  bool
	configFile   string
	filterString string // Declared once for the entire cmd package
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "gh-bulk-pr",
	Short: "A high-performance CLI to manage GitHub PRs in bulk",
	Long: `gh-bulk-pr-manager is a professional CLI tool designed to handle 
multiple GitHub Pull Requests simultaneously with advanced filtering 
and safety features like Dry Run.`,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return initializeConfig(cmd)
	},
}

// ExecuteWithContext is called by main.go
func ExecuteWithContext(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx)
}

func init() {
	// Persistent Flags (available to all subcommands)
	rootCmd.PersistentFlags().StringVarP(&repo, "repo", "r", "", "Repository (owner/repo)")
	rootCmd.PersistentFlags().StringVarP(&token, "token", "t", "", "GitHub Personal Access Token")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Preview changes without applying them")
	rootCmd.PersistentFlags().BoolVarP(&interactive, "interactive", "i", false, "Enable interactive TUI mode")
	rootCmd.PersistentFlags().StringVar(&configFile, "config", "", "Config file (default: $HOME/.gh-bulk-pr.yaml)")

	// Bind flags to Viper for environment variable support
	viper.BindPFlag("repo", rootCmd.PersistentFlags().Lookup("repo"))
	viper.BindPFlag("token", rootCmd.PersistentFlags().Lookup("token"))
	viper.BindPFlag("dry_run", rootCmd.PersistentFlags().Lookup("dry-run"))
	viper.BindPFlag("interactive", rootCmd.PersistentFlags().Lookup("interactive"))

	// Register SUBCOMMANDS
	// Note: Ensure these variables (ListCmd, ViewCmd, etc.) are exported in their respective files
	rootCmd.AddCommand(ListCmd)
	rootCmd.AddCommand(ViewCmd)
	rootCmd.AddCommand(AssignCmd)
	rootCmd.AddCommand(LabelCmd)
	rootCmd.AddCommand(MergeCmd) // Added Merge command
	rootCmd.AddCommand(CloseCmd)
	rootCmd.AddCommand(VersionCmd)
}

func initializeConfig(cmd *cobra.Command) error {
	if configFile != "" {
		viper.SetConfigFile(configFile)
	} else {
		home, _ := os.UserHomeDir()
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".gh-bulk-pr")
	}

	viper.SetEnvPrefix("GH_BULK")
	viper.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	viper.AutomaticEnv()

	_ = viper.ReadInConfig()

	// Validation logic
	name := cmd.Name()
	skipValidation := map[string]bool{"help": true, "version": true, "completion": true, "gh-bulk-pr": true}

	if !skipValidation[name] {
		// Priority: Flag > Viper (Env/Config)
		finalRepo := repo
		if finalRepo == "" {
			finalRepo = viper.GetString("repo")
		}

		finalToken := token
		if finalToken == "" {
			finalToken = viper.GetString("token")
		}

		if finalRepo == "" {
			return fmt.Errorf("repository is required. Use --repo or GH_BULK_REPO")
		}
		if finalToken == "" {
			return fmt.Errorf("GitHub token is required. Use --token or GH_BULK_TOKEN")
		}
	}
	return nil
}

// --- SHARED UTILS (To avoid DuplicateDecl in subcommands) ---

// confirmAction asks for user validation
func confirmAction(message string) bool {
	fmt.Printf("%s (y/N): ", message)
	var response string
	fmt.Scanln(&response)
	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

// printResults displays a clean summary after a bulk operation
func printResults(results []types.Result) {
	successCount := 0
	fmt.Println("\n--- Execution Summary ---")
	for _, res := range results {
		if res.Error == nil {
			fmt.Printf("✅ PR #%d: Operation successful\n", res.PRNumber)
			successCount++
		} else {
			fmt.Printf("❌ PR #%d: Failed (%v)\n", res.PRNumber, res.Error)
		}
	}
	fmt.Printf("\n🎉 Completed: %d Success, %d Failed\n", successCount, len(results)-successCount)
}

// splitAndTrim cleans comma-separated inputs
func splitAndTrim(s string) []string {
	if s == "" {
		return []string{}
	}
	parts := strings.Split(s, ",")
	var result []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
