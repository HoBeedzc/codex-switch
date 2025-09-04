package cmd

import (
	"fmt"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:     "rm <profile-name>",
	Aliases: []string{"remove", "delete"},
	Short:   "Remove a profile",
	Long:    `Remove an existing profile. This action cannot be undone (though a backup is created).`,
	Args:    cobra.ExactArgs(1),
	RunE:    runRemove,
}

func init() {
	rootCmd.AddCommand(rmCmd)

	rmCmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")
	rmCmd.Flags().BoolP("interactive", "i", false, "Always prompt for confirmation")
}

func runRemove(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	profileName := args[0]
	force, _ := cmd.Flags().GetBool("force")
	interactive, _ := cmd.Flags().GetBool("interactive")

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Check if this is the current profile
	currentProfile, _ := manager.GetCurrentProfileName()
	isCurrentProfile := currentProfile == profileName

	// Handle conflicting flags
	if force && interactive {
		return fmt.Errorf("cannot use both --force and --interactive flags")
	}

	// Confirmation logic
	if !force {
		// Always prompt if interactive flag is set, or if neither force nor interactive is set (default behavior)
		shouldPrompt := interactive || (!force && !interactive)

		if shouldPrompt {
			message := fmt.Sprintf("Are you sure you want to delete profile '%s'?", profileName)
			if isCurrentProfile {
				message += " (This is your current active profile)"
			}

			// Use true as default to avoid showing 'n' in the prompt
			confirmed, err := ui.PromptForConfirmation(message, true)
			if err != nil {
				return err
			}

			if !confirmed {
				fmt.Println("Delete operation cancelled.")
				return nil
			}
		}
	}

	// Delete the profile
	if err := manager.DeleteProfile(profileName); err != nil {
		return fmt.Errorf("failed to delete profile: %w", err)
	}

	fmt.Printf("Profile '%s' deleted successfully!\n", profileName)

	if isCurrentProfile {
		fmt.Println("No profile is currently active. Use 'codex-switch use <profile>' to activate a profile.")
	}

	return nil
}
