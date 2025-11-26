package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"syscall"

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var (
	useInteractive bool
	launch         bool
	emptyMode      bool
	refreshCurrent bool
	restoreMode    bool
	previousMode   bool
	noSave         bool

	// Pre-compiled regex pattern for better performance
	codexVersionPattern = regexp.MustCompile(`codex\s+(version\s+|v)?\d+\.\d+`)
)

var useCmd = &cobra.Command{
	Use:     "use [profile-name]",
	Aliases: []string{"switch"},
	Short:   "Switch to a profile and apply configuration changes",
	Long: `Switch to the specified Codex configuration profile and apply real configuration changes.

By default, any modifications made to ~/.codex/auth.json or ~/.codex/config.toml
will be saved back to the current profile before switching to a new profile.
Use --no-save to skip saving current configuration.

Options:
  -e, --empty        Use empty mode (clear all configurations for OAuth login)
  -l, --launch       Launch Codex CLI after switching profile
  -i, --interactive  Interactive selection mode
  -f, --refresh      Refresh current active profile (re-apply current configuration)
  -r, --restore      Restore from empty mode to the previous profile
  -p, --previous     Switch to the previously used profile
  --no-save          Do not save current configuration before switching

If no profile name is provided, interactive selection is used.
Empty mode clears all existing Codex configurations to allow OAuth login.
Refresh mode re-applies the current active profile configuration without switching.
Restore mode returns from empty mode to the profile that was active before entering empty mode.
Previous mode switches to the profile that was used before the current one.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runUse,
}

func init() {
	useCmd.Flags().BoolVarP(&useInteractive, "interactive", "i", false, "Interactive selection mode")
	useCmd.Flags().BoolVarP(&launch, "launch", "l", false, "Launch Codex CLI after switching profile")
	useCmd.Flags().BoolVarP(&emptyMode, "empty", "e", false, "Use empty mode (clear all configurations for OAuth login)")
	useCmd.Flags().BoolVarP(&refreshCurrent, "refresh", "f", false, "Refresh current active profile (re-apply current configuration)")
	useCmd.Flags().BoolVarP(&restoreMode, "restore", "r", false, "Restore from empty mode to the previous profile")
	useCmd.Flags().BoolVarP(&previousMode, "previous", "p", false, "Switch to the previously used profile")
	useCmd.Flags().BoolVar(&noSave, "no-save", false, "Do not save current configuration before switching")

	rootCmd.AddCommand(useCmd)
}

// findCodexExecutable looks for the codex CLI executable
func findCodexExecutable() (string, error) {
	// Check if CODEX_BIN environment variable is set
	if codexBin := os.Getenv("CODEX_BIN"); codexBin != "" {
		if isCodexCLI(codexBin) {
			return codexBin, nil
		}
		return "", fmt.Errorf("CODEX_BIN points to invalid codex executable: %s", codexBin)
	}

	// Use exec.LookPath to find codex in PATH
	codexPath, err := exec.LookPath("codex")
	if err != nil {
		return "", fmt.Errorf("codex CLI executable not found in PATH. Please ensure 'codex' command is available")
	}

	// Validate it's actually the codex CLI
	if !isCodexCLI(codexPath) {
		return "", fmt.Errorf("found 'codex' executable but it doesn't appear to be Codex CLI")
	}

	return codexPath, nil
}

// isCodexCLI checks if the given executable is the codex CLI by running --version
func isCodexCLI(execPath string) bool {
	cmd := exec.Command(execPath, "--version")
	output, err := cmd.Output()
	if err != nil {
		return false
	}

	outputStr := strings.ToLower(string(output))

	// Look for specific codex-cli patterns
	if strings.Contains(outputStr, "codex-cli") {
		return true
	}

	// Use pre-compiled regex pattern for better performance
	// This matches patterns like "codex version 1.2.3" or "codex v1.2.3"
	return codexVersionPattern.MatchString(outputStr)
}

// launchCodexCLI launches the codex CLI with the specified profile
func launchCodexCLI(profileName string) error {
	// Find the codex executable
	codexPath, err := findCodexExecutable()
	if err != nil {
		return err
	}

	ui.Info(fmt.Sprintf("Starting Codex CLI with profile '%s'... (Press Ctrl+C or type 'exit' to return)", profileName))

	// Create command with terminal inheritance
	cmd := exec.Command(codexPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command and handle exit codes
	err = cmd.Run()
	if err != nil {
		// Try to get exit code information
		if exitError, ok := err.(*exec.ExitError); ok {
			// Check if it was interrupted (Ctrl+C)
			if runtime.GOOS != "windows" {
				if status, ok := exitError.Sys().(syscall.WaitStatus); ok {
					if status.Signaled() && (status.Signal() == syscall.SIGINT || status.Signal() == syscall.SIGTERM) {
						// Normal interruption, treat as successful end
						ui.Info("Codex session ended")
						return nil
					}
				}
			}
			// Other non-zero exit codes - warn but don't fail
			return fmt.Errorf("codex CLI exited with code %d. Launch manually with: codex", exitError.ExitCode())
		}
		// Other types of errors
		return fmt.Errorf("failed to run Codex CLI: %w", err)
	}

	// Normal exit (code 0)
	ui.Info("Codex session ended")
	return nil
}

func runUse(cmd *cobra.Command, args []string) error {
	manager, err := setupManager()
	if err != nil {
		return fmt.Errorf("failed to setup manager: %w", err)
	}

	// Handle refresh flag
	if refreshCurrent {
		return runRefreshCurrent(manager)
	}

	// Handle restore flag - restore from empty mode to previous profile
	if restoreMode {
		return runRestoreMode(manager)
	}

	// Handle previous flag - switch to the previously used profile
	if previousMode {
		return runPreviousMode(manager)
	}

	var profileName string

	// If empty mode flag is set, use empty mode directly
	if emptyMode {
		profileName = "__EMPTY_MODE__"
	} else if useInteractive || len(args) == 0 {
		// If interactive flag is set or no args provided, go interactive
		profileName, err = selectProfileInteractive(manager, "switch to")
		if err != nil {
			return fmt.Errorf("failed to select profile: %w", err)
		}
		if profileName == "" {
			return nil
		}
	} else if len(args) > 0 {
		profileName = args[0]
	}

	// Handle empty mode
	if profileName == "__EMPTY_MODE__" {
		if err := runEmptyMode(manager); err != nil {
			return err
		}

		ui.Success("Empty mode activated - all Codex configurations cleared")
		ui.Info("You can now use OpenAI OAuth login in Codex CLI.")

		// Launch codex if requested
		if launch {
			if err := launchCodexCLI("empty mode"); err != nil {
				ui.Warning(fmt.Sprintf("Failed to launch Codex: %s. Launch manually with: codex", err.Error()))
			}
		}
		return nil
	}

	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	currentProfile, _ := manager.GetCurrentProfileName()
	if currentProfile == profileName {
		ui.Success(fmt.Sprintf("Profile '%s' is already active", profileName))

		// Launch codex if requested, even when profile is already active
		if launch {
			if err := launchCodexCLI(profileName); err != nil {
				ui.Warning(fmt.Sprintf("Failed to launch Codex: %s. Launch manually with: codex", err.Error()))
			}
		}
		return nil
	}

	// Load profile
	profile, err := manager.LoadProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load profile: %w", err)
	}

	// Apply real configuration changes
	if err := runRealSwitch(manager, profile); err != nil {
		return err
	}

	// Switch to the profile (update state)
	if err := manager.SetCurrentProfile(profileName); err != nil {
		return fmt.Errorf("failed to switch to profile '%s': %w", profileName, err)
	}

	ui.Success(fmt.Sprintf("Successfully switched to profile '%s'", profileName))
	ui.Info("Configuration files updated.")

	// Launch codex if requested
	if launch {
		if err := launchCodexCLI(profileName); err != nil {
			ui.Warning(fmt.Sprintf("Failed to launch Codex: %s. Launch manually with: codex", err.Error()))
		}
	}

	return nil
}

func runEmptyMode(manager *config.Manager) error {
	// Ask for confirmation before clearing configurations
	confirmed, err := ui.PromptForConfirmation(
		"This will clear all Codex configurations. Continue?",
		false, // default to NO for safety
	)
	if err != nil {
		return fmt.Errorf("confirmation prompt failed: %w", err)
	}
	if !confirmed {
		return fmt.Errorf("operation cancelled by user")
	}

	// Create configuration applier
	configApplier, err := config.NewConfigurationApplier(manager)
	if err != nil {
		return fmt.Errorf("failed to create configuration applier: %w", err)
	}

	// Save current configuration before entering empty mode (unless --no-save is specified)
	if !noSave {
		currentProfileName, _ := manager.GetCurrentProfileName()
		if currentProfileName != "" {
			// Save current config to the current profile
			if err := configApplier.SaveCurrentConfigToProfile(currentProfileName); err != nil {
				// Log warning but don't fail the operation
				ui.Warning(fmt.Sprintf("Could not save current configuration: %s", err.Error()))
			} else {
				ui.Info(fmt.Sprintf("Current configuration saved to profile '%s'", currentProfileName))
			}
		}
	}

	// Clear Codex configurations
	if err := configApplier.ClearCodexConfig(); err != nil {
		return fmt.Errorf("failed to clear codex configurations: %w", err)
	}

	// Clear current profile state
	if err := manager.ClearCurrentProfile(); err != nil {
		return fmt.Errorf("failed to clear current profile state: %w", err)
	}

	return nil
}

func runRealSwitch(manager *config.Manager, profile *config.Profile) error {
	// Create configuration applier
	configApplier, err := config.NewConfigurationApplier(manager)
	if err != nil {
		return fmt.Errorf("failed to create configuration applier: %w", err)
	}

	// Save current configuration before switching (unless --no-save is specified)
	if !noSave {
		currentProfileName, _ := manager.GetCurrentProfileName()
		if currentProfileName != "" && currentProfileName != profile.Name {
			// Save current config to the current profile
			if err := configApplier.SaveCurrentConfigToProfile(currentProfileName); err != nil {
				// Log warning but don't fail the switch
				ui.Warning(fmt.Sprintf("Could not save current configuration: %s", err.Error()))
			} else {
				ui.Info(fmt.Sprintf("Current configuration saved to profile '%s'", currentProfileName))
			}
		}
	}

	if err := configApplier.ApplyProfile(profile.Name); err != nil {
		return fmt.Errorf("failed to apply configuration changes: %w", err)
	}

	return nil
}

func runRefreshCurrent(manager *config.Manager) error {
	// Get current profile name
	currentProfileName, err := manager.GetCurrentProfileName()
	if err != nil {
		return fmt.Errorf("failed to get current profile: %w", err)
	}

	if currentProfileName == "" {
		return fmt.Errorf("no profile is currently active. Use 'codex-switch use <profile>' to switch to a profile first")
	}

	// Check if profile exists
	if !manager.ProfileExists(currentProfileName) {
		return fmt.Errorf("current profile '%s' does not exist", currentProfileName)
	}

	ui.Info(fmt.Sprintf("Refreshing current profile '%s'...", currentProfileName))

	// Load profile
	profile, err := manager.LoadProfile(currentProfileName)
	if err != nil {
		return fmt.Errorf("failed to load profile: %w", err)
	}

	// Apply real configuration changes
	if err := runRealSwitch(manager, profile); err != nil {
		return err
	}

	ui.Success(fmt.Sprintf("Profile '%s' refreshed successfully", currentProfileName))
	ui.Info("Configuration files updated.")

	// Launch codex if requested
	if launch {
		if err := launchCodexCLI(currentProfileName); err != nil {
			ui.Warning(fmt.Sprintf("Failed to launch Codex: %s. Launch manually with: codex", err.Error()))
		}
	}

	return nil
}

func runRestoreMode(manager *config.Manager) error {
	// Get the previous profile name
	previousProfileName, err := manager.GetPreviousProfileName()
	if err != nil {
		return fmt.Errorf("failed to get previous profile: %w", err)
	}

	if previousProfileName == "" {
		return fmt.Errorf("no previous profile found to restore. Use this option after entering empty mode")
	}

	// Check if the previous profile still exists
	if !manager.ProfileExists(previousProfileName) {
		return fmt.Errorf("previous profile '%s' no longer exists", previousProfileName)
	}

	ui.Info(fmt.Sprintf("Restoring from empty mode to profile '%s'...", previousProfileName))

	// Load profile
	profile, err := manager.LoadProfile(previousProfileName)
	if err != nil {
		return fmt.Errorf("failed to load profile: %w", err)
	}

	// Apply real configuration changes
	if err := runRealSwitch(manager, profile); err != nil {
		return err
	}

	// Switch to the profile (update state)
	if err := manager.SetCurrentProfile(previousProfileName); err != nil {
		return fmt.Errorf("failed to restore to profile '%s': %w", previousProfileName, err)
	}

	ui.Success(fmt.Sprintf("Successfully restored to profile '%s'", previousProfileName))
	ui.Info("Configuration files updated.")

	// Launch codex if requested
	if launch {
		if err := launchCodexCLI(previousProfileName); err != nil {
			ui.Warning(fmt.Sprintf("Failed to launch Codex: %s. Launch manually with: codex", err.Error()))
		}
	}

	return nil
}

func runPreviousMode(manager *config.Manager) error {
	// Get the previous profile name
	previousProfileName, err := manager.GetPreviousProfileName()
	if err != nil {
		return fmt.Errorf("failed to get previous profile: %w", err)
	}

	if previousProfileName == "" {
		return fmt.Errorf("no previous profile found. This option is available after you've switched profiles at least once")
	}

	// Check if the previous profile still exists
	if !manager.ProfileExists(previousProfileName) {
		return fmt.Errorf("previous profile '%s' no longer exists", previousProfileName)
	}

	// Get current profile for display
	currentProfileName, _ := manager.GetCurrentProfileName()
	if currentProfileName == previousProfileName {
		ui.Success(fmt.Sprintf("Profile '%s' is already active", previousProfileName))

		// Launch codex if requested, even when profile is already active
		if launch {
			if err := launchCodexCLI(previousProfileName); err != nil {
				ui.Warning(fmt.Sprintf("Failed to launch Codex: %s. Launch manually with: codex", err.Error()))
			}
		}
		return nil
	}

	ui.Info(fmt.Sprintf("Switching to previous profile '%s'...", previousProfileName))

	// Load profile
	profile, err := manager.LoadProfile(previousProfileName)
	if err != nil {
		return fmt.Errorf("failed to load profile: %w", err)
	}

	// Apply real configuration changes
	if err := runRealSwitch(manager, profile); err != nil {
		return err
	}

	// Switch to the profile (update state)
	if err := manager.SetCurrentProfile(previousProfileName); err != nil {
		return fmt.Errorf("failed to switch to profile '%s': %w", previousProfileName, err)
	}

	ui.Success(fmt.Sprintf("Successfully switched to previous profile '%s'", previousProfileName))
	ui.Info("Configuration files updated.")

	// Launch codex if requested
	if launch {
		if err := launchCodexCLI(previousProfileName); err != nil {
			ui.Warning(fmt.Sprintf("Failed to launch Codex: %s. Launch manually with: codex", err.Error()))
		}
	}

	return nil
}
