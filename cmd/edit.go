package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit [profile-name]",
	Short: "Edit a profile configuration",
	Long:  `Edit the configuration of a specific profile using your default editor. If no profile name is provided, you'll be prompted to select one.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runEdit,
}

func init() {
	rootCmd.AddCommand(editCmd)
	
	editCmd.Flags().StringP("editor", "e", "", "Editor to use (overrides $EDITOR)")
}

func runEdit(cmd *cobra.Command, args []string) error {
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

		selectedProfile, err := ui.PromptForSelection("Select profile to edit", profileNames, 0)
		if err != nil {
			return fmt.Errorf("failed to select profile: %w", err)
		}

		profileName = selectedProfile
	}

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Determine editor
	editor, _ := cmd.Flags().GetString("editor")
	if editor == "" {
		editor = os.Getenv("EDITOR")
		if editor == "" {
			editor = "vi" // fallback
		}
	}

	// Get profile file path
	profilePath := fmt.Sprintf("%s/%s.yaml", manager.GetProfilesDir(), profileName)

	// Open editor
	editorCmd := exec.Command(editor, profilePath)
	editorCmd.Stdin = os.Stdin
	editorCmd.Stdout = os.Stdout
	editorCmd.Stderr = os.Stderr

	if err := editorCmd.Run(); err != nil {
		return fmt.Errorf("failed to run editor: %w", err)
	}

	// Validate the edited profile
	_, err = manager.LoadProfile(profileName)
	if err != nil {
		fmt.Printf("Warning: Profile validation failed: %v\n", err)
		
		retry, err := ui.PromptForConfirmation("Do you want to edit again?", true)
		if err != nil {
			return err
		}

		if retry {
			return runEdit(cmd, []string{profileName})
		}
	} else {
		fmt.Printf("Profile '%s' updated successfully!\n", profileName)
	}

	return nil
}