package cmd

import (
	"fmt"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var cpCmd = &cobra.Command{
	Use:   "cp [source-profile] [destination-profile]",
	Short: "Copy a profile",
	Long: `Copy an existing profile to create a new one with the same configuration.

Options:
• No arguments: Interactive selection for both source and destination
• source-profile: Specify source profile, interactive input for destination name
• source-profile destination-profile: Specify both source and destination profiles
• --interactive/-i: Force interactive mode even when arguments are provided
• --force/-f: Overwrite destination if it exists without confirmation`,
	Args: cobra.MaximumNArgs(2),
	RunE: runCopy,
}

func init() {
	rootCmd.AddCommand(cpCmd)

	cpCmd.Flags().BoolP("force", "f", false, "Overwrite destination if it exists")
	cpCmd.Flags().BoolP("interactive", "i", false, "Prompt before operations")
}

func runCopy(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	force, _ := cmd.Flags().GetBool("force")
	interactive, _ := cmd.Flags().GetBool("interactive")

	var srcName, destName string

	// Get list of profiles for interactive selection
	profiles, err := manager.ListProfiles()
	if err != nil {
		return fmt.Errorf("failed to list profiles: %w", err)
	}

	if len(profiles) == 0 {
		fmt.Println("No profiles found. Use 'codex-switch new' to create your first profile.")
		return nil
	}

	// Determine source profile
	if len(args) >= 1 && !interactive {
		srcName = args[0]
	} else {
		// Interactive selection for source profile
		currentProfileName, _ := manager.GetCurrentProfileName()

		var displayOptions []string
		var profileNames []string
		defaultIndex := 0
		for i, profile := range profiles {
			isCurrent := profile.Name == currentProfileName
			displayName := profile.Name
			if isCurrent {
				displayName += " (current)"
				defaultIndex = i
			}
			if profile.Description != "" {
				displayName += " - " + profile.Description
			}
			displayOptions = append(displayOptions, displayName)
			profileNames = append(profileNames, profile.Name)
		}

		label := "Select source profile to copy"
		if currentProfileName != "" {
			label += " (current: " + currentProfileName + ")"
		}

		selectedDisplay, err := ui.PromptForSelection(label, displayOptions, defaultIndex)
		if err != nil {
			return fmt.Errorf("failed to select source profile: %w", err)
		}

		// Find the corresponding profile name
		for i, display := range displayOptions {
			if display == selectedDisplay {
				srcName = profileNames[i]
				break
			}
		}
	}

	// Check if source profile exists
	if !manager.ProfileExists(srcName) {
		return fmt.Errorf("source profile '%s' does not exist", srcName)
	}

	// Determine destination name
	if len(args) >= 2 && !interactive {
		destName = args[1]
	} else {
		// Interactive input for destination name
		destName, err = ui.PromptForString(fmt.Sprintf("Enter name for copy of profile '%s'", srcName), "")
		if err != nil {
			return fmt.Errorf("failed to get destination profile name: %w", err)
		}

		if destName == "" {
			fmt.Println("Copy operation cancelled - no name provided.")
			return nil
		}
	}

	// Prevent copying to the same name
	if srcName == destName {
		fmt.Printf("Source and destination names are the same ('%s'). Nothing to do.\n", srcName)
		return nil
	}

	// Check if destination profile exists
	if manager.ProfileExists(destName) {
		if !force {
			overwrite, err := ui.PromptForConfirmation(
				fmt.Sprintf("Destination profile '%s' already exists. This will permanently replace it. Continue?", destName), false)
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
