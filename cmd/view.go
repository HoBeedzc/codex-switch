package cmd

import (
	"fmt"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var viewCmd = &cobra.Command{
	Use:   "view [profile-name]",
	Short: "View profile configuration",
	Long:  `View the configuration of a specific profile. If no profile name is provided, you'll be prompted to select one.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runView,
}

func init() {
	rootCmd.AddCommand(viewCmd)
	
	viewCmd.Flags().BoolP("yaml", "y", false, "Output in YAML format")
	viewCmd.Flags().BoolP("config-only", "c", false, "Show only configuration section")
}

func runView(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	var profileName string

	if len(args) > 0 {
		profileName = args[0]
	} else {
		// Prompt for profile selection
		profiles, err := manager.ListProfiles()
		if err != nil {
			return fmt.Errorf("failed to list profiles: %w", err)
		}

		if len(profiles) == 0 {
			fmt.Println("No profiles found. Use 'codex-switch new' to create your first profile.")
			return nil
		}

		profileNames := make([]string, len(profiles))
		for i, profile := range profiles {
			profileNames[i] = profile.Name
		}

		selectedProfile, err := ui.PromptForSelection("Select profile to view", profileNames, 0)
		if err != nil {
			return fmt.Errorf("failed to select profile: %w", err)
		}

		profileName = selectedProfile
	}

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Load profile
	profile, err := manager.LoadProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load profile '%s': %w", profileName, err)
	}

	yamlOutput, _ := cmd.Flags().GetBool("yaml")
	configOnly, _ := cmd.Flags().GetBool("config-only")

	if yamlOutput {
		var data []byte
		var err error

		if configOnly {
			data, err = yaml.Marshal(profile.Config)
		} else {
			data, err = yaml.Marshal(profile)
		}

		if err != nil {
			return fmt.Errorf("failed to marshal profile to YAML: %w", err)
		}

		fmt.Print(string(data))
	} else {
		currentProfileName, _ := manager.GetCurrentProfileName()
		isCurrent := currentProfileName == profileName
		printProfile(profile, isCurrent, true)
	}

	return nil
}