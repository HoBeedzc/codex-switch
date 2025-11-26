package cmd

import (
	"fmt"
	"os"

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

// Version is the current version of codex-switch
const Version = "1.1.0"

var rootCmd = &cobra.Command{
	Use:   "codex-switch",
	Short: "A CLI tool for managing Codex configuration profiles",
	Long: `Codex Switch is a CLI tool that allows you to manage multiple Codex configuration 
profiles and switch between them effortlessly. Perfect for developers working with 
different projects or environments that require different Codex settings.`,
	Version: Version,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Skip update check for update command itself and version/help flags
		if cmd.Name() == "update" || cmd.Name() == "help" {
			return
		}

		// Run update check (non-blocking for network requests)
		checkForUpdateInBackground()
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.SetVersionTemplate(`{{printf "%s version %s\n" .Name .Version}}`)
}

// checkForUpdateInBackground checks for updates and prints a notice if available
func checkForUpdateInBackground() {
	manager, err := config.NewManager()
	if err != nil {
		return
	}

	currentVersion := Version

	// First, check cached version (instant, no network)
	cachedVersion := manager.GetCachedLatestVersion()
	if cachedVersion != "" && isNewerVersion(currentVersion, cachedVersion) {
		printUpdateNotice(currentVersion, cachedVersion)
		return
	}

	// If cache is expired, check for updates (with network)
	if manager.ShouldCheckUpdate() {
		latestVersion, hasUpdate, err := manager.CheckForUpdate(currentVersion)
		if err != nil {
			return // Silently fail, don't interrupt user
		}

		if hasUpdate {
			printUpdateNotice(currentVersion, latestVersion)
		}
	}
}

// printUpdateNotice prints a notice about available update
func printUpdateNotice(currentVersion, latestVersion string) {
	fmt.Fprintln(os.Stderr)
	ui.Info(fmt.Sprintf("A new version is available: %s → %s", currentVersion, latestVersion))
	fmt.Fprintln(os.Stderr, "  Run 'codex-switch update' to upgrade.")
	fmt.Fprintln(os.Stderr)
}

// isNewerVersion checks if latestVersion is newer than currentVersion
func isNewerVersion(current, latest string) bool {
	// Simple version comparison
	current = trimVersionPrefix(current)
	latest = trimVersionPrefix(latest)

	currentParts := parseVersion(current)
	latestParts := parseVersion(latest)

	for i := 0; i < 3; i++ {
		if latestParts[i] > currentParts[i] {
			return true
		}
		if latestParts[i] < currentParts[i] {
			return false
		}
	}
	return false
}

func trimVersionPrefix(v string) string {
	if len(v) > 0 && v[0] == 'v' {
		return v[1:]
	}
	return v
}

func parseVersion(v string) [3]int {
	var parts [3]int
	fmt.Sscanf(v, "%d.%d.%d", &parts[0], &parts[1], &parts[2])
	return parts
}
