package cmd

import (
	"fmt"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var cpCmd = &cobra.Command{
	Use:   "cp <source-profile> <destination-profile>",
	Short: "Copy a profile",
	Long:  `Copy an existing profile to create a new one with the same configuration.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runCopy,
}

func init() {
	rootCmd.AddCommand(cpCmd)
	
	cpCmd.Flags().BoolP("force", "f", false, "Overwrite destination if it exists")
}

func runCopy(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	srcName := args[0]
	destName := args[1]
	force, _ := cmd.Flags().GetBool("force")

	// Check if source profile exists
	if !manager.ProfileExists(srcName) {
		return fmt.Errorf("source profile '%s' does not exist", srcName)
	}

	// Check if destination profile exists
	if manager.ProfileExists(destName) {
		if !force {
			overwrite, err := ui.PromptForConfirmation(
				fmt.Sprintf("Profile '%s' already exists. Overwrite?", destName), false)
			if err != nil {
				return err
			}
			if !overwrite {
				fmt.Println("Copy operation cancelled.")
				return nil
			}
		}

		// Delete existing destination profile
		if err := manager.DeleteProfile(destName); err != nil {
			return fmt.Errorf("failed to remove existing profile: %w", err)
		}
	}

	// Copy the profile
	if err := manager.CopyProfile(srcName, destName); err != nil {
		return fmt.Errorf("failed to copy profile: %w", err)
	}

	fmt.Printf("Profile '%s' copied to '%s' successfully!\n", srcName, destName)

	return nil
}