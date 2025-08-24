package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/importer"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var importCmd = &cobra.Command{
	Use:   "import <file-path> [profile-name]",
	Short: "Import a profile from a file",
	Long:  `Import a profile configuration from a .cxs file or YAML file.`,
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runImport,
}

func init() {
	rootCmd.AddCommand(importCmd)
	
	importCmd.Flags().BoolP("force", "f", false, "Overwrite existing profile")
	importCmd.Flags().BoolP("rename", "r", false, "Allow renaming during import")
}

func runImport(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	filePath := args[0]
	force, _ := cmd.Flags().GetBool("force")
	allowRename, _ := cmd.Flags().GetBool("rename")

	// Convert to absolute path if not already
	if !filepath.IsAbs(filePath) {
		filePath, err = filepath.Abs(filePath)
		if err != nil {
			return fmt.Errorf("failed to resolve file path: %w", err)
		}
	}

	// Import the profile
	imp := importer.New()
	profile, err := imp.ImportProfile(filePath)
	if err != nil {
		return fmt.Errorf("failed to import profile: %w", err)
	}

	// Determine profile name
	var profileName string
	if len(args) > 1 {
		profileName = args[1]
		profile.Name = profileName
	} else {
		profileName = profile.Name
	}

	// Handle existing profile
	if manager.ProfileExists(profileName) {
		if !force {
			if allowRename {
				// Offer to rename
				newName, err := ui.PromptForString(
					fmt.Sprintf("Profile '%s' exists. Enter new name", profileName), 
					fmt.Sprintf("%s-imported", profileName))
				if err != nil {
					return err
				}
				
				if strings.TrimSpace(newName) == "" {
					return fmt.Errorf("profile name cannot be empty")
				}
				
				profileName = strings.TrimSpace(newName)
				profile.Name = profileName
				
				// Check if new name also exists
				if manager.ProfileExists(profileName) {
					return fmt.Errorf("profile '%s' also exists", profileName)
				}
			} else {
				overwrite, err := ui.PromptForConfirmation(
					fmt.Sprintf("Profile '%s' already exists. Overwrite?", profileName), false)
				if err != nil {
					return err
				}
				
				if !overwrite {
					fmt.Println("Import operation cancelled.")
					return nil
				}
			}
		}
	}

	// Save the imported profile
	if err := manager.SaveProfile(profile); err != nil {
		return fmt.Errorf("failed to save imported profile: %w", err)
	}

	fmt.Printf("Profile '%s' imported successfully!\n", profileName)

	// Ask if user wants to switch to this profile
	switchNow, err := ui.PromptForConfirmation("Switch to this profile now?", false)
	if err == nil && switchNow {
		if err := manager.SetCurrentProfile(profileName); err != nil {
			fmt.Printf("Warning: Failed to switch to imported profile: %v\n", err)
		} else {
			fmt.Printf("Switched to profile '%s'\n", profileName)
		}
	}

	return nil
}