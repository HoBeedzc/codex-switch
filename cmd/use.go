package cmd

import (
	"fmt"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var (
	skipVSCode     bool
	useInteractive bool
)

var useCmd = &cobra.Command{
	Use:     "use [profile-name]",
	Aliases: []string{"switch"},
	Short:   "Switch to a profile and apply configuration changes",
	Long:    `Switch to the specified Codex configuration profile and apply real configuration changes. If no profile name is provided, you'll be prompted to select one.`,
	Args:    cobra.MaximumNArgs(1),
	RunE:    runUse,
}

func init() {
	useCmd.Flags().BoolVarP(&skipVSCode, "skip-vscode", "", false, "Skip VSCode settings update")
	useCmd.Flags().BoolVarP(&useInteractive, "interactive", "i", false, "Interactive selection mode")

	rootCmd.AddCommand(useCmd)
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

	return nil
}

func runRealSwitch(manager *config.Manager, profile *config.Profile) error {
	// Create real switch manager
	realSwitchManager, err := config.NewRealSwitchManager(manager)
	if err != nil {
		return fmt.Errorf("failed to create real switch manager: %w", err)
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
	if err := realSwitchManager.SwitchToProfile(profile.Name); err != nil {
		return fmt.Errorf("failed to apply real configuration changes: %w", err)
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
