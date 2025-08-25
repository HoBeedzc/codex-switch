package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var useCmd = &cobra.Command{
	Use:     "use [profile-name]",
	Aliases: []string{"switch"},
	Short:   "Switch to a profile",
	Long:    `Switch to the specified Codex configuration profile. If no profile name is provided, you'll be prompted to select one.`,
	Args:    cobra.MaximumNArgs(1),
	RunE:    runUse,
}

func init() {
	rootCmd.AddCommand(useCmd)
}

func runUse(cmd *cobra.Command, args []string) error {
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

		selectedProfile, err := ui.PromptForSelection("Select profile to use", profileNames, 0)
		if err != nil {
			return fmt.Errorf("failed to select profile: %w", err)
		}

		profileName = selectedProfile
	}

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Check if it's already the current profile
	currentProfile, _ := manager.GetCurrentProfileName()
	if currentProfile == profileName {
		green := color.New(color.FgGreen).SprintFunc()
		fmt.Printf("Profile '%s' is already active %s\n", profileName, green("✓"))
		return nil
	}

	// Switch to the profile
	if err := manager.SetCurrentProfile(profileName); err != nil {
		return fmt.Errorf("failed to switch to profile '%s': %w", profileName, err)
	}

	green := color.New(color.FgGreen).SprintFunc()
	fmt.Printf("Switched to profile '%s' %s\n", profileName, green("✓"))

	return nil
}
