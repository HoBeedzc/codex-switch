package cmd

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update codex-switch to the latest version",
	Long: `Check for updates and upgrade codex-switch to the latest version.

This command will:
  1. Check GitHub releases for the latest version
  2. Compare with the current installed version
  3. Download and replace the binary if a newer version is available

Examples:
  codex-switch update          # Check and update to latest version
  codex-switch update --check  # Only check for updates without installing
  codex-switch update --yes    # Update without confirmation prompt`,
	RunE: runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)

	updateCmd.Flags().BoolP("check", "c", false, "Only check for updates without installing")
	updateCmd.Flags().BoolP("yes", "y", false, "Skip confirmation prompt")
}

func runUpdate(cmd *cobra.Command, args []string) error {
	checkOnly, _ := cmd.Flags().GetBool("check")
	skipConfirm, _ := cmd.Flags().GetBool("yes")

	currentVersion := Version

	ui.Info(fmt.Sprintf("Current version: %s", currentVersion))
	fmt.Println()
	fmt.Println("Checking for updates...")
	fmt.Println()

	// Initialize manager for update checking
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize: %w", err)
	}

	// Fetch latest release info from GitHub
	release, err := manager.GetLatestRelease()
	if err != nil {
		ui.Error(fmt.Sprintf("Failed to check for updates: %s", err))
		fmt.Println()
		fmt.Println("  Please check your internet connection and try again.")
		return nil
	}

	latestVersion := strings.TrimPrefix(release.TagName, "v")
	publishedAt := ""
	if release.PublishedAt != "" {
		if t, err := time.Parse(time.RFC3339, release.PublishedAt); err == nil {
			publishedAt = t.Format("2006-01-02")
		}
	}

	// Update cache after successful check
	manager.CheckForUpdate(currentVersion)

	// Compare versions: if currentVersion >= latestVersion, no update needed
	if compareVersions(currentVersion, latestVersion) >= 0 {
		ui.Success(fmt.Sprintf("You are already on the latest version (%s)", currentVersion))
		return nil
	}

	// New version available
	ui.Success("New version available!")
	fmt.Println()
	fmt.Printf("  Current:  %s\n", currentVersion)
	fmt.Printf("  Latest:   %s", latestVersion)
	if publishedAt != "" {
		fmt.Printf(" (released: %s)", publishedAt)
	}
	fmt.Println()
	fmt.Println()

	if checkOnly {
		fmt.Println("Run 'codex-switch update' to install.")
		return nil
	}

	// Find the appropriate asset for current platform
	asset, err := findAssetForPlatform(release.Assets)
	if err != nil {
		return fmt.Errorf("failed to find download for your platform: %w", err)
	}

	// Confirm update
	if !skipConfirm {
		confirmed, err := ui.PromptForConfirmation("Do you want to update?", true)
		if err != nil {
			return err
		}
		if !confirmed {
			fmt.Println("Update cancelled.")
			return nil
		}
	}

	fmt.Println()

	// Get current executable path
	execPath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	// Download and replace
	if err := downloadAndReplace(asset, execPath); err != nil {
		// Check if it's a permission error
		if os.IsPermission(err) {
			ui.Warning("Permission denied. Try running with sudo:")
			fmt.Println()
			fmt.Println("  sudo codex-switch update")
			return nil
		}
		return fmt.Errorf("failed to update: %w", err)
	}

	fmt.Println()
	ui.Success(fmt.Sprintf("Successfully updated to v%s!", latestVersion))
	return nil
}

// findAssetForPlatform finds the appropriate asset for the current OS and architecture
func findAssetForPlatform(assets []config.GitHubAsset) (*config.GitHubAsset, error) {
	goos := runtime.GOOS
	goarch := runtime.GOARCH

	// Build expected asset name
	expectedName := fmt.Sprintf("codex-switch-%s-%s", goos, goarch)
	if goos == "windows" {
		expectedName += ".exe"
	}

	for _, asset := range assets {
		if asset.Name == expectedName {
			return &asset, nil
		}
	}

	return nil, fmt.Errorf("no binary available for %s/%s", goos, goarch)
}

// downloadAndReplace downloads the new binary and replaces the current one
func downloadAndReplace(asset *config.GitHubAsset, execPath string) error {
	fmt.Printf("Downloading %s...\n", asset.Name)

	client := &http.Client{
		Timeout: 5 * time.Minute,
	}

	resp, err := client.Get(asset.BrowserDownloadURL)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status %d", resp.StatusCode)
	}

	// Create a temporary file
	tmpFile, err := os.CreateTemp("", "codex-switch-update-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath) // Clean up on failure

	// Download with progress bar
	totalSize := resp.ContentLength
	if totalSize > 0 {
		err = downloadWithProgress(resp.Body, tmpFile, totalSize)
	} else {
		_, err = io.Copy(tmpFile, resp.Body)
	}
	tmpFile.Close()

	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}

	// Make the new binary executable
	if err := os.Chmod(tmpPath, 0755); err != nil {
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	// Replace the old binary
	// First, try to remove the old one (may fail on Windows while running)
	// On Unix, we can replace while running
	if err := os.Rename(tmpPath, execPath); err != nil {
		// On some systems, we need to remove first then copy
		if err := os.Remove(execPath); err != nil {
			return err
		}
		// Copy instead of rename (cross-device)
		if err := copyFile(tmpPath, execPath); err != nil {
			return err
		}
	}

	return nil
}

// downloadWithProgress downloads data while showing a progress bar
func downloadWithProgress(reader io.Reader, writer io.Writer, totalSize int64) error {
	buf := make([]byte, 32*1024)
	var downloaded int64
	barWidth := 30

	for {
		n, err := reader.Read(buf)
		if n > 0 {
			_, writeErr := writer.Write(buf[:n])
			if writeErr != nil {
				return writeErr
			}
			downloaded += int64(n)

			// Update progress bar
			progress := float64(downloaded) / float64(totalSize)
			filled := int(progress * float64(barWidth))
			bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
			sizeMB := float64(totalSize) / 1024 / 1024

			fmt.Printf("\r[%s] %.0f%%  %.2f MB", bar, progress*100, sizeMB)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}

	fmt.Println()
	return nil
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	if err != nil {
		return err
	}

	return os.Chmod(dst, 0755)
}
