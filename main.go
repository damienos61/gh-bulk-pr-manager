package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/username/gh-bulk-pr-manager/cmd"
)

func main() {
	// 1. Context management with Interruption handling (Ctrl+C)
	// This ensures graceful shutdown during bulk operations.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 2. Automatic Repository Detection & Injection
	// We try GITHUB_REPOSITORY first, then local git config.
	autoInjectRepo()

	// 3. Execution of the Command Tree
	if err := cmd.ExecuteWithContext(ctx); err != nil {
		// Since we handle errors here, we ensure a clean exit with a red cross icon
		fmt.Fprintf(os.Stderr, "\033[31m❌ Error: %v\033[0m\n", err)
		os.Exit(1)
	}
}

// autoInjectRepo detects the repository from env or local git and injects it into os.Args
func autoInjectRepo() {
	// Check if repo is already provided manually
	for _, arg := range os.Args {
		if arg == "-r" || arg == "--repo" || strings.HasPrefix(arg, "--repo=") {
			return
		}
	}

	// Try to get repo from Environment Variable
	repo := os.Getenv("GITHUB_REPOSITORY")

	// If env is empty, try to detect from local git config
	if repo == "" {
		repo = detectLocalRepo()
	}

	// If no repo found or we are just calling help/version, do nothing
	if repo == "" || len(os.Args) < 2 {
		return
	}

	// Skip injection for non-repo commands
	firstArg := os.Args[1]
	skipCommands := map[string]bool{
		"help":       true,
		"version":    true,
		"completion": true,
		"-h":         true,
		"--help":     true,
		"-v":         true,
		"--version":  true,
	}

	if skipCommands[firstArg] {
		return
	}

	// Inject --repo at the second position (after program name)
	newArgs := make([]string, 0, len(os.Args)+2)
	newArgs = append(newArgs, os.Args[0])
	newArgs = append(newArgs, "--repo", repo)
	newArgs = append(newArgs, os.Args[1:]...)
	os.Args = newArgs
}

// detectLocalRepo runs a git command to find the current origin URL
func detectLocalRepo() string {
	// Executes: git remote get-url origin
	out, err := exec.Command("git", "remote", "get-url", "origin").Output()
	if err != nil {
		return ""
	}

	urlStr := strings.TrimSpace(string(out))

	// Handle SSH format: git@github.com:owner/repo.git
	if strings.HasPrefix(urlStr, "git@") {
		parts := strings.Split(urlStr, ":")
		if len(parts) > 1 {
			repoPath := strings.TrimSuffix(parts[1], ".git")
			return repoPath
		}
	}

	// Handle HTTPS format: https://github.com/owner/repo.git
	if strings.HasPrefix(urlStr, "http") {
		parts := strings.Split(urlStr, "/")
		if len(parts) > 4 {
			owner := parts[len(parts)-2]
			name := strings.TrimSuffix(parts[len(parts)-1], ".git")
			return fmt.Sprintf("%s/%s", owner, name)
		}
	}

	return ""
}
