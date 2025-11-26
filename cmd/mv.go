package cmd

import (
	"fmt"

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/templates"
	"github.com/HoBeedzc/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var mvCmd = &cobra.Command{
	Use:   "mv [old-name] [new-name]",
	Short: "Rename a profile or template",
	Long: `Rename an existing profile or template. This updates the name and maintains all configuration settings.

Profile Operations:
• No arguments: Interactive selection for both source and destination
• old-name: Specify source profile, interactive input for destination name
• old-name new-name: Specify both source and destination profiles

Template Operations:
• -t: Interactive selection for both source and destination templates
• -t old-template: Specify source template, interactive input for destination name  
• -t old-template new-template: Specify both source and destination templates

Note: Built-in templates cannot be renamed.

Options:
• --interactive/-i: Force interactive mode even when arguments are provided
• --force/-f: Overwrite destination if it exists without confirmation
• --template/-t: Operate on templates instead of profiles`,
	Args: cobra.MaximumNArgs(2),
	RunE: runMove,
}

func init() {
	rootCmd.AddCommand(mvCmd)

	mvCmd.Flags().BoolP("force", "f", false, "Overwrite destination if it exists")
	mvCmd.Flags().BoolP("interactive", "i", false, "Prompt before operations")
	mvCmd.Flags().BoolP("template", "t", false, "Operate on templates instead of profiles")
}

func runMove(cmd *cobra.Command, args []string) error {
	templateFlag, _ := cmd.Flags().GetBool("template")

	if templateFlag {
		return runTemplateMove(cmd, args)
	}

	return runProfileMove(cmd, args)
}

func runProfileMove(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	force, _ := cmd.Flags().GetBool("force")
	interactive, _ := cmd.Flags().GetBool("interactive")

	var oldName, newName string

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
		oldName = args[0]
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

		label := "Select source profile to rename"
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
				oldName = profileNames[i]
				break
			}
		}
	}

	// Check if source profile exists
	if !manager.ProfileExists(oldName) {
		return fmt.Errorf("source profile '%s' does not exist", oldName)
	}

	// Determine destination name
	if len(args) >= 2 && !interactive {
		newName = args[1]
	} else {
		// Interactive input for destination name
		newName, err = ui.PromptForString(fmt.Sprintf("Enter new name for profile '%s'", oldName), "")
		if err != nil {
			return fmt.Errorf("failed to get new profile name: %w", err)
		}

		if newName == "" {
			fmt.Println("Rename operation cancelled - no name provided.")
			return nil
		}
	}

	// Prevent renaming to the same name
	if oldName == newName {
		fmt.Printf("Source and destination names are the same ('%s'). Nothing to do.\n", oldName)
		return nil
	}

	// Check if destination profile exists
	if manager.ProfileExists(newName) {
		if !force {
			overwrite, err := ui.PromptForConfirmation(
				fmt.Sprintf("Destination profile '%s' already exists. This will permanently delete it. Continue?", newName), false)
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

func runTemplateMove(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	templateManager := templates.NewManager(manager.GetTemplatesDir())
	if err := templateManager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	force, _ := cmd.Flags().GetBool("force")
	interactive, _ := cmd.Flags().GetBool("interactive")

	var oldName, newName string

	// Get list of custom templates (exclude builtin for renaming)
	allTemplates, err := templateManager.ListTemplates()
	if err != nil {
		return fmt.Errorf("failed to list templates: %w", err)
	}

	// Filter out builtin templates for source selection (can't rename builtin)
	var customTemplates []templates.Template
	for _, template := range allTemplates {
		if !templateManager.IsBuiltinTemplate(template.Name) {
			customTemplates = append(customTemplates, template)
		}
	}

	if len(customTemplates) == 0 {
		fmt.Println("No custom templates found to rename. Built-in templates cannot be renamed.")
		return nil
	}

	// Determine source template
	if len(args) >= 1 && !interactive {
		oldName = args[0]
	} else {
		// Interactive selection for source template (custom only)
		var displayOptions []string
		var templateNames []string

		for _, template := range customTemplates {
			displayName := template.Name
			if template.Description != "" {
				displayName += " - " + template.Description
			}
			displayOptions = append(displayOptions, displayName)
			templateNames = append(templateNames, template.Name)
		}

		selectedDisplay, err := ui.PromptForSelection("Select custom template to rename", displayOptions, 0)
		if err != nil {
			return fmt.Errorf("failed to select source template: %w", err)
		}

		// Find the corresponding template name
		for i, display := range displayOptions {
			if display == selectedDisplay {
				oldName = templateNames[i]
				break
			}
		}
	}

	// Check if source template exists and is not builtin
	if !templateManager.TemplateExists(oldName) {
		return fmt.Errorf("template '%s' does not exist", oldName)
	}

	if templateManager.IsBuiltinTemplate(oldName) {
		return fmt.Errorf("cannot rename built-in template")
	}

	// Determine destination name
	if len(args) >= 2 && !interactive {
		newName = args[1]
	} else {
		// Interactive input for destination name
		newName, err = ui.PromptForString(fmt.Sprintf("Enter new name for template '%s'", oldName), "")
		if err != nil {
			return fmt.Errorf("failed to get new template name: %w", err)
		}

		if newName == "" {
			fmt.Println("Rename operation cancelled - no name provided.")
			return nil
		}
	}

	// Prevent renaming to the same name
	if oldName == newName {
		fmt.Printf("Source and destination names are the same ('%s'). Nothing to do.\n", oldName)
		return nil
	}

	// Check if destination is a builtin template
	if templateManager.IsBuiltinTemplate(newName) {
		return fmt.Errorf("cannot overwrite built-in template '%s'", newName)
	}

	// Check if destination template exists
	if templateManager.TemplateExists(newName) {
		if !force {
			overwrite, err := ui.PromptForConfirmation(
				fmt.Sprintf("Template '%s' already exists. This will permanently replace it. Continue?", newName), false)
			if err != nil {
				return err
			}
			if !overwrite {
				fmt.Println("Rename operation cancelled.")
				return nil
			}
		}

		// Delete existing destination template (only custom templates can be deleted)
		if err := templateManager.DeleteTemplate(newName); err != nil {
			return fmt.Errorf("failed to remove existing template: %w", err)
		}
	}

	// Rename the template
	if err := templateManager.RenameTemplate(oldName, newName); err != nil {
		return fmt.Errorf("failed to rename template: %w", err)
	}

	fmt.Printf("Template '%s' renamed to '%s' successfully!\n", oldName, newName)

	return nil
}
