package cmd

import (
	"fmt"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var mvCmd = &cobra.Command{
	Use:   "mv <old-name> <new-name>",
	Short: "Rename a profile",
	Long:  `Rename an existing profile. This updates the profile name and maintains all configuration settings.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runMove,
}

func init() {
	rootCmd.AddCommand(mvCmd)

	mvCmd.Flags().BoolP("force", "f", false, "Overwrite destination if it exists")
}

func runMove(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	oldName := args[0]
	newName := args[1]
	force, _ := cmd.Flags().GetBool("force")

	// Check if source profile exists
	if !manager.ProfileExists(oldName) {
		return fmt.Errorf("profile '%s' does not exist", oldName)
	}

	// Check if destination profile exists
	if manager.ProfileExists(newName) {
		if !force {
			overwrite, err := ui.PromptForConfirmation(
				fmt.Sprintf("Profile '%s' already exists. Overwrite?", newName), false)
			if err != nil {
				return err
			}
			if !overwrite {
				fmt.Println("Rename operation cancelled.")
				return nil
			}
		}

		// Delete existing destination profile
		if err := manager.DeleteProfile(newName); err != nil {
			return fmt.Errorf("failed to remove existing profile: %w", err)
		}
	}

	// Rename the profile
	if err := manager.RenameProfile(oldName, newName); err != nil {
		return fmt.Errorf("failed to rename profile: %w", err)
	}

	fmt.Printf("Profile '%s' renamed to '%s' successfully!\n", oldName, newName)

	return nil
}
