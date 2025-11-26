package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

const npmPackageName = "@hobeeliu/codex-switch"

type installationType int

const (
	installTypeUnknown installationType = iota
	installTypeNPM
	installTypeManual
)

var (
	uninstallFull   bool
	uninstallYes    bool
	uninstallDryRun bool
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Completely uninstall codex-switch from your system",
	Long: `Completely uninstall codex-switch from your system.

This command will:
  1. Remove configuration files (state, history, templates)
  2. Optionally remove profiles directory (use --full)
  3. Uninstall the codex-switch binary

The uninstall method is automatically detected:
  - If installed via npm: runs 'npm uninstall -g @hobeeliu/codex-switch'
  - If installed manually: removes the binary file directly`,
	RunE: runUninstall,
}

func init() {
	uninstallCmd.Flags().BoolVarP(&uninstallFull, "full", "f", false, "Remove all files including profiles directory")
	uninstallCmd.Flags().BoolVarP(&uninstallYes, "yes", "y", false, "Skip confirmation prompt")
	uninstallCmd.Flags().BoolVar(&uninstallDryRun, "dry-run", false, "Show what would be deleted without actually deleting")
	rootCmd.AddCommand(uninstallCmd)
}

func runUninstall(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	configDir := manager.GetConfigDir()

	// Detect installation type
	installType, execPath, npmGlobalDir := detectInstallationType()

	// Display uninstall plan
	fmt.Println()
	if uninstallDryRun {
		ui.Info("Dry run - showing what would be uninstalled:")
	} else {
		ui.Info("Uninstall plan:")
	}
	fmt.Println()

	// Step 1: Configuration files
	configExists := false
	if _, err := os.Stat(configDir); err == nil {
		configExists = true
	}

	itemsToDelete, err := collectItemsToDelete(configDir, uninstallFull)
	if err != nil {
		return fmt.Errorf("failed to collect items: %w", err)
	}

	fmt.Println(ui.Bold("1. Configuration files:"))
	if configExists && len(itemsToDelete) > 0 {
		for _, item := range itemsToDelete {
			fmt.Printf("   %s %s\n", ui.Yellow("•"), item.path)
		}
		if !uninstallFull {
			profilesDir := filepath.Join(configDir, config.ProfilesDirName)
			if _, err := os.Stat(profilesDir); err == nil {
				fmt.Printf("   %s %s %s\n", ui.Cyan("○"), profilesDir, ui.Dim("(preserved, use --full to remove)"))
			}
		}
	} else {
		fmt.Printf("   %s No configuration found\n", ui.Dim("○"))
	}
	fmt.Println()

	// Step 2: Binary uninstallation
	fmt.Println(ui.Bold("2. Binary uninstallation:"))
	switch installType {
	case installTypeNPM:
		fmt.Printf("   %s Detected: npm installation\n", ui.Green("✓"))
		fmt.Printf("   %s Will run: %s\n", ui.Yellow("•"), ui.Cyan("npm uninstall -g "+npmPackageName))
		if npmGlobalDir != "" {
			fmt.Printf("   %s npm global dir: %s\n", ui.Dim("○"), npmGlobalDir)
		}
	case installTypeManual:
		fmt.Printf("   %s Detected: manual installation\n", ui.Green("✓"))
		fmt.Printf("   %s Will remove: %s\n", ui.Yellow("•"), execPath)
	default:
		fmt.Printf("   %s Could not detect installation type\n", ui.Yellow("!"))
		fmt.Printf("   %s Binary path: %s\n", ui.Dim("○"), execPath)
		fmt.Printf("   %s Will attempt to remove binary directly\n", ui.Yellow("•"))
	}
	fmt.Println()

	// Dry run - exit here
	if uninstallDryRun {
		return nil
	}

	// Confirm uninstallation
	if !uninstallYes {
		confirmed, err := ui.PromptForConfirmation("This will completely remove codex-switch. Are you sure?", false)
		if err != nil {
			return fmt.Errorf("failed to get confirmation: %w", err)
		}
		if !confirmed {
			ui.Info("Uninstall cancelled.")
			return nil
		}
	}

	fmt.Println()

	// Step 1: Delete configuration files
	if len(itemsToDelete) > 0 {
		ui.Info("Removing configuration files...")
		var deleteErrors []error
		deletedCount := 0

		for _, item := range itemsToDelete {
			var err error
			if item.isDir {
				err = os.RemoveAll(item.path)
			} else {
				err = os.Remove(item.path)
			}

			if err != nil {
				deleteErrors = append(deleteErrors, fmt.Errorf("failed to delete %s: %w", item.path, err))
			} else {
				deletedCount++
			}
		}

		// If full uninstall, try to remove the base directory if empty
		if uninstallFull {
			_ = os.Remove(configDir)
		}

		if len(deleteErrors) > 0 {
			ui.Warning(fmt.Sprintf("Deleted %d items with %d errors:", deletedCount, len(deleteErrors)))
			for _, e := range deleteErrors {
				ui.Error("  " + e.Error())
			}
		} else {
			ui.Success(fmt.Sprintf("Removed %d configuration item(s).", deletedCount))
		}
	}

	// Step 2: Uninstall binary
	fmt.Println()
	ui.Info("Uninstalling binary...")

	var uninstallErr error
	switch installType {
	case installTypeNPM:
		uninstallErr = uninstallViaNPM()
	case installTypeManual:
		uninstallErr = uninstallManual(execPath)
	default:
		// Try manual uninstall as fallback
		uninstallErr = uninstallManual(execPath)
	}

	if uninstallErr != nil {
		ui.Error(fmt.Sprintf("Failed to uninstall binary: %v", uninstallErr))
		fmt.Println()
		ui.Info("You may need to manually uninstall:")
		if installType == installTypeNPM {
			fmt.Printf("  %s npm uninstall -g %s\n", ui.Yellow("•"), npmPackageName)
		} else {
			fmt.Printf("  %s rm %s\n", ui.Yellow("•"), execPath)
		}
		return uninstallErr
	}

	fmt.Println()
	ui.Success("codex-switch has been completely uninstalled!")
	fmt.Println()
	ui.Info("Thank you for using codex-switch. Goodbye! 👋")

	return nil
}

// detectInstallationType detects how codex-switch was installed
func detectInstallationType() (installationType, string, string) {
	execPath, err := os.Executable()
	if err != nil {
		return installTypeUnknown, "", ""
	}

	// Resolve symlinks to get the real path
	realPath, err := filepath.EvalSymlinks(execPath)
	if err != nil {
		realPath = execPath
	}

	// Check if it's an npm installation
	// npm installations typically have paths like:
	// - /usr/local/lib/node_modules/@hobeeliu/codex-switch/...
	// - /Users/xxx/.npm-global/lib/node_modules/@hobeeliu/codex-switch/...
	// - C:\Users\xxx\AppData\Roaming\npm\node_modules\@hobeeliu\codex-switch\...
	if strings.Contains(realPath, "node_modules") {
		npmGlobalDir := getNPMGlobalDir()
		return installTypeNPM, realPath, npmGlobalDir
	}

	// Check if the binary is in npm global bin directory
	npmGlobalDir := getNPMGlobalDir()
	if npmGlobalDir != "" {
		npmBinDir := filepath.Join(npmGlobalDir, "bin")
		if strings.HasPrefix(realPath, npmBinDir) || strings.HasPrefix(execPath, npmBinDir) {
			return installTypeNPM, realPath, npmGlobalDir
		}

		// Also check if it's in the npm prefix directly (Windows style)
		if strings.HasPrefix(realPath, npmGlobalDir) || strings.HasPrefix(execPath, npmGlobalDir) {
			return installTypeNPM, realPath, npmGlobalDir
		}
	}

	// Check if npm package is installed (final fallback check)
	if isNPMPackageInstalled() {
		return installTypeNPM, realPath, npmGlobalDir
	}

	return installTypeManual, realPath, ""
}

// getNPMGlobalDir gets the npm global installation directory
func getNPMGlobalDir() string {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "npm", "root", "-g")
	} else {
		cmd = exec.Command("npm", "root", "-g")
	}
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

// isNPMPackageInstalled checks if the npm package is installed globally
func isNPMPackageInstalled() bool {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "npm", "list", "-g", npmPackageName, "--depth=0")
	} else {
		cmd = exec.Command("npm", "list", "-g", npmPackageName, "--depth=0")
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), npmPackageName)
}

// uninstallViaNPM uninstalls the package via npm
func uninstallViaNPM() error {
	fmt.Printf("Running: npm uninstall -g %s\n", npmPackageName)
	fmt.Println()

	// On Windows, npm is actually npm.cmd, so we need to use the shell
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "npm", "uninstall", "-g", npmPackageName)
	} else {
		cmd = exec.Command("npm", "uninstall", "-g", npmPackageName)
	}

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "CODEX_SWITCH_SKIP_CLEANUP=1") // Skip preuninstall script cleanup since we already cleaned up

	return cmd.Run()
}

// uninstallManual removes the binary file directly
func uninstallManual(execPath string) error {
	// Get the actual executable path (in case we're running from a symlink)
	actualPath, err := os.Executable()
	if err != nil {
		actualPath = execPath
	}

	// Resolve symlinks
	realPath, err := filepath.EvalSymlinks(actualPath)
	if err != nil {
		realPath = actualPath
	}

	// On Windows, we can't delete a running executable directly
	// We need to use a workaround
	if runtime.GOOS == "windows" {
		return uninstallManualWindows(actualPath, realPath)
	}

	// On Unix, we can delete the running executable
	// First, try to remove any symlinks pointing to the binary
	if actualPath != realPath {
		fmt.Printf("Removing symlink: %s\n", actualPath)
		if err := os.Remove(actualPath); err != nil && !os.IsNotExist(err) {
			ui.Warning(fmt.Sprintf("Could not remove symlink: %v", err))
		}
	}

	// Remove the actual binary
	fmt.Printf("Removing binary: %s\n", realPath)
	if err := os.Remove(realPath); err != nil {
		return fmt.Errorf("failed to remove binary: %w", err)
	}

	return nil
}

// uninstallManualWindows handles uninstallation on Windows
func uninstallManualWindows(execPath, realPath string) error {
	// On Windows, we can't delete a running executable directly
	// We create a batch script that waits for the process to exit, then deletes the files

	// Normalize paths for batch script (use backslashes)
	execPath = filepath.Clean(execPath)
	realPath = filepath.Clean(realPath)

	// Build the batch script content
	var batBuilder strings.Builder
	batBuilder.WriteString("@echo off\r\n")
	batBuilder.WriteString(":: Wait for the main process to exit\r\n")
	batBuilder.WriteString("ping 127.0.0.1 -n 2 >nul\r\n") // Wait ~1 second
	batBuilder.WriteString(":retry\r\n")

	// Delete the executable path
	batBuilder.WriteString(fmt.Sprintf("del /f /q \"%s\" 2>nul\r\n", execPath))
	batBuilder.WriteString(fmt.Sprintf("if exist \"%s\" (\r\n", execPath))
	batBuilder.WriteString("    ping 127.0.0.1 -n 2 >nul\r\n")
	batBuilder.WriteString("    goto retry\r\n")
	batBuilder.WriteString(")\r\n")

	// If realPath is different, delete it too
	if realPath != execPath {
		batBuilder.WriteString(fmt.Sprintf("del /f /q \"%s\" 2>nul\r\n", realPath))
	}

	// Delete the batch script itself
	batBuilder.WriteString("del /f /q \"%~f0\"\r\n")

	batContent := batBuilder.String()

	// Create temp batch file
	tmpDir := os.TempDir()
	batPath := filepath.Join(tmpDir, "codex-switch-uninstall.bat")

	if err := os.WriteFile(batPath, []byte(batContent), 0755); err != nil {
		return fmt.Errorf("failed to create uninstall script: %w", err)
	}

	// Run the batch script detached from this process
	// Using "start" with empty title ("") to run in background without new window
	cmd := exec.Command("cmd", "/c", "start", "", "/b", batPath)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start uninstall script: %w", err)
	}

	fmt.Println("Uninstall script started. The binary will be removed shortly after exit.")
	return nil
}

type deleteItem struct {
	path  string
	isDir bool
}

func collectItemsToDelete(configDir string, full bool) ([]deleteItem, error) {
	var items []deleteItem

	// Check if config directory exists
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		return items, nil
	}

	profilesDir := filepath.Join(configDir, config.ProfilesDirName)
	templatesDir := filepath.Join(configDir, config.TemplatesDirName)
	stateFile := filepath.Join(configDir, config.StateFileName)
	historyFile := filepath.Join(configDir, config.HistoryFileName)
	updateCacheFile := filepath.Join(configDir, config.UpdateCacheFileName)

	// Files to always delete
	filesToCheck := []string{
		stateFile,
		historyFile,
		updateCacheFile,
	}

	// Directories to always delete
	dirsToCheck := []string{
		templatesDir,
	}

	// Add profiles directory if full uninstall
	if full {
		dirsToCheck = append(dirsToCheck, profilesDir)
	}

	// Check files
	for _, file := range filesToCheck {
		if _, err := os.Stat(file); err == nil {
			items = append(items, deleteItem{path: file, isDir: false})
		}
	}

	// Check directories
	for _, dir := range dirsToCheck {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			items = append(items, deleteItem{path: dir, isDir: true})
		}
	}

	return items, nil
}
