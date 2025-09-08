package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var (
	skipVSCode     bool
	useInteractive bool
	launch         bool
)

var useCmd = &cobra.Command{
	Use:     "use [profile-name]",
	Aliases: []string{"switch"},
	Short:   "Switch to a profile and apply configuration changes",
	Long: `Switch to the specified Codex configuration profile and apply real configuration changes.

Options:
  -l, --launch       Launch Codex CLI after switching profile
  -i, --interactive  Interactive selection mode  
  --skip-vscode      Skip VSCode settings update

If no profile name is provided, interactive selection is used.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runUse,
}

func init() {
	useCmd.Flags().BoolVarP(&skipVSCode, "skip-vscode", "", false, "Skip VSCode settings update")
	useCmd.Flags().BoolVarP(&useInteractive, "interactive", "i", false, "Interactive selection mode")
	useCmd.Flags().BoolVarP(&launch, "launch", "l", false, "Launch Codex CLI after switching profile")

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
		return "", fmt.Errorf("Codex CLI executable not found in PATH. Please ensure 'codex' command is available")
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
	return strings.Contains(outputStr, "codex-cli") || strings.Contains(outputStr, "codex")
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
			return fmt.Errorf("Codex CLI exited with code %d. Launch manually with: codex", exitError.ExitCode())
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

	var profileName string

	// If interactive flag is set or no args provided, go interactive
	if useInteractive || len(args) == 0 {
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

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Check if it's already the current profile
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
	fmt.Println("\nConfiguration files updated:")
	fmt.Println("  - ~/.codex/auth.json")
	fmt.Println("  - ~/.codex/config.toml")
	if !skipVSCode {
		fmt.Println("  - VSCode settings.json")
	}
	ui.Info("Changes are now active. You may need to restart VSCode for changes to take effect.")

	// Launch codex if requested
	if launch {
		if err := launchCodexCLI(profileName); err != nil {
			ui.Warning(fmt.Sprintf("Failed to launch Codex: %s. Launch manually with: codex", err.Error()))
		}
	}

	return nil
}

func runRealSwitch(manager *config.Manager, profile *config.Profile) error {
	// Create configuration applier
	configApplier, err := config.NewConfigurationApplier(manager)
	if err != nil {
		return fmt.Errorf("failed to create configuration applier: %w", err)
	}

	// Validate VSCode installation if not skipping
	if !skipVSCode {
		vscodeManager, err := config.NewVSCodeManager()
		if err != nil {
			ui.Warning(err.Error())
			fmt.Println("Continuing without VSCode integration...")
			skipVSCode = true
		} else {
			if err := vscodeManager.ValidateVSCodeInstallation(); err != nil {
				ui.Warning(err.Error())
				fmt.Println("Continuing without VSCode integration...")
				skipVSCode = true
			}
		}
	}

	fmt.Println("Applying real configuration changes...")

	// Apply the configuration changes
	if err := configApplier.ApplyProfile(profile.Name); err != nil {
		return fmt.Errorf("failed to apply configuration changes: %w", err)
	}

	// Handle VSCode settings separately for better error handling
	if !skipVSCode {
		if err := applyVSCodeSettings(profile); err != nil {
			ui.Warning(fmt.Sprintf("Failed to update VSCode settings: %s", err.Error()))
			fmt.Println("Codex configuration was still applied successfully.")
		}
	}

	return nil
}

func applyVSCodeSettings(profile *config.Profile) error {
	vscodeManager, err := config.NewVSCodeManager()
	if err != nil {
		return err
	}

	// Extract VSCode config from profile
	var vscodeConfig *config.VSCodeConfig
	if profile.Config.PluginConfiguration != nil {
		if vscodeData, exists := profile.Config.PluginConfiguration["vscode_config"]; exists {
			if vscodeMap, ok := vscodeData.(map[string]interface{}); ok {
				vscodeConfig = &config.VSCodeConfig{}
				if apiBase, ok := vscodeMap["chatgpt.apiBase"].(string); ok {
					vscodeConfig.APIBase = apiBase
				}
				if config, ok := vscodeMap["chatgpt.config"].(map[string]interface{}); ok {
					vscodeConfig.Config = config
				}
			}
		}
	}

	if vscodeConfig == nil {
		// Create default VSCode config based on profile
		vscodeConfig = &config.VSCodeConfig{
			APIBase: profile.Config.BaseURL,
			Config: map[string]interface{}{
				"preferred_auth_method": "apikey",
				"model":                 profile.Config.Model,
			},
		}
	}

	return vscodeManager.ApplySettings(vscodeConfig)
}
