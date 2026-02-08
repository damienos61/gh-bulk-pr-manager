package cmd

import (
	"fmt"
	"runtime"

	"github.com/spf13/cobra"
)

var (
	// Populated at build time using:
	// go build -ldflags="-X 'github.com/username/gh-bulk-pr-manager/cmd.Version=0.1.0' -X 'github.com/username/gh-bulk-pr-manager/cmd.Commit=$(git rev-parse --short HEAD)'"
	Version   = "0.1.0"
	Commit    = "none"
	BuildDate = "unknown"
	short     bool
)

// VersionCmd represents the version command
var VersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version and system information",
	Long:  `Display the version number, build metadata, and system environment of gh-bulk-pr-manager.`,
	Example: `  gh-bulk-pr version
  gh-bulk-pr version --short`,
	Run: func(cmd *cobra.Command, args []string) {
		if short {
			fmt.Printf("v%s\n", Version)
			return
		}

		fmt.Printf("🚀 gh-bulk-pr-manager\n")
		fmt.Printf("----------------------------------------\n")
		fmt.Printf("  %-12s %s\n", "Version:", Version)
		fmt.Printf("  %-12s %s\n", "Commit:", Commit)
		fmt.Printf("  %-12s %s\n", "BuildDate:", BuildDate)
		fmt.Printf("  %-12s %s/%s\n", "Platform:", runtime.GOOS, runtime.GOARCH)
		fmt.Printf("  %-12s %s\n", "Go Version:", runtime.Version())
		fmt.Printf("----------------------------------------\n")

		// Petit clin d'œil : on pourrait ajouter ici une vérification d'update via l'API GitHub
		fmt.Println("🔗 Check for updates at: https://github.com/username/gh-bulk-pr-manager")
	},
}

func init() {
	VersionCmd.Flags().BoolVarP(&short, "short", "s", false, "Print only the version number")
}
