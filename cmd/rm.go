package cmd

import (
	"fmt"

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/templates"
	"github.com/HoBeedzc/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var rmCmd = &cobra.Command{
	Use:     "rm [profile-name]",
	Aliases: []string{"remove", "delete"},
	Short:   "Remove a profile or template",
	Long: `Remove an existing profile or template. This action cannot be undone.

Use -t/--template to remove templates:
- If template exists: delete the template
- Builtin templates cannot be deleted (protection)

Examples:
  codex-switch rm myprofile           # Remove profile 'myprofile'
  codex-switch rm -t mytemplate       # Remove template 'mytemplate'
  codex-switch rm -t                  # Interactive template selection for removal

Profile Options:
• No arguments: Interactive selection menu will be displayed
• profile-name: Delete specific profile by name
• --current: Delete the currently active profile
• --all: Delete all profiles
• --force/-f or --yes/-y: Skip confirmation prompt
• --interactive/-i: Always prompt for confirmation

Template Options:
• -t template-name: Delete specific template by name
• -t (no name): Interactive template selection`,
	Args: cobra.MaximumNArgs(1),
	RunE: runRemove,
}

func init() {
	rootCmd.AddCommand(rmCmd)

	rmCmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")
	rmCmd.Flags().BoolP("yes", "y", false, "Automatically confirm deletion (same as --force)")
	rmCmd.Flags().BoolP("interactive", "i", false, "Always prompt for confirmation")
	rmCmd.Flags().BoolP("current", "c", false, "Delete the current active profile")
	rmCmd.Flags().BoolP("all", "a", false, "Delete all profiles")
	rmCmd.Flags().BoolP("template", "t", false, "Delete template instead of profile")
}

func runRemove(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	// Get flag values
	force, _ := cmd.Flags().GetBool("force")
	yes, _ := cmd.Flags().GetBool("yes")
	interactive, _ := cmd.Flags().GetBool("interactive")
	current, _ := cmd.Flags().GetBool("current")
	all, _ := cmd.Flags().GetBool("all")
	isTemplate, _ := cmd.Flags().GetBool("template")

	// Treat --yes same as --force for automatic confirmation
	autoConfirm := force || yes

	// Check if we're dealing with templates
	if isTemplate {
		return handleTemplateRemoval(manager, args, autoConfirm, interactive)
	}

	// Validate flag combinations for profile removal
	if err := validateFlags(autoConfirm, interactive, current, all, len(args)); err != nil {
		return err
	}

	// Handle different profile operation modes
	if all {
		return handleDeleteAll(manager, autoConfirm, interactive)
	}

	if current {
		return handleDeleteCurrent(manager, autoConfirm, interactive)
	}

	// Handle single profile deletion (existing logic)
	return handleDeleteSingle(manager, args, autoConfirm, interactive)
}

// validateFlags checks for conflicting flag combinations and invalid usage
func validateFlags(force, interactive, current, all bool, argCount int) error {
	// Check for conflicting confirmation flags
	if force && interactive {
		return fmt.Errorf("cannot use both --force and --interactive flags")
	}

	// Check for conflicting operation flags
	if current && all {
		return fmt.Errorf("cannot use both --current and --all flags")
	}

	// Check for invalid argument combinations
	if (current || all) && argCount > 0 {
		return fmt.Errorf("cannot specify profile name when using --current or --all flags")
	}

	return nil
}

// handleDeleteAll deletes all profiles with confirmation
func handleDeleteAll(manager *config.Manager, force, interactive bool) error {
	profiles, err := manager.ListProfiles()
	if err != nil {
		return fmt.Errorf("failed to list profiles: %w", err)
	}

	if len(profiles) == 0 {
		fmt.Println("No profiles found to delete.")
		return nil
	}

	// Confirmation for bulk deletion
	if !force {
		shouldPrompt := interactive || (!force && !interactive)
		if shouldPrompt {
			message := fmt.Sprintf("Are you sure you want to delete ALL %d profiles? This cannot be undone", len(profiles))
			confirmed, err := ui.PromptForConfirmation(message, false)
			if err != nil {
				return err
			}
			if !confirmed {
				fmt.Println("Delete operation cancelled.")
				return nil
			}
		}
	}

	// Delete all profiles
	var deletedCount int
	var errors []string

	for _, profile := range profiles {
		if err := manager.DeleteProfile(profile.Name); err != nil {
			errors = append(errors, fmt.Sprintf("failed to delete profile '%s': %v", profile.Name, err))
		} else {
			deletedCount++
		}
	}

	// Report results
	if deletedCount > 0 {
		fmt.Printf("Successfully deleted %d profile(s).\n", deletedCount)
	}

	if len(errors) > 0 {
		fmt.Printf("Encountered %d error(s):\n", len(errors))
		for _, errMsg := range errors {
			fmt.Printf("  • %s\n", errMsg)
		}
	}

	if deletedCount > 0 {
		fmt.Println("No profile is currently active. Use 'codex-switch new' to create a new profile.")
	}

	return nil
}

// handleDeleteCurrent deletes the currently active profile
func handleDeleteCurrent(manager *config.Manager, force, interactive bool) error {
	currentProfileName, err := manager.GetCurrentProfileName()
	if err != nil {
		return fmt.Errorf("failed to get current profile: %w", err)
	}

	if currentProfileName == "" {
		fmt.Println("No profile is currently active.")
		return nil
	}

	// Check if profile still exists
	if !manager.ProfileExists(currentProfileName) {
		fmt.Printf("Current profile '%s' no longer exists.\n", currentProfileName)
		return nil
	}

	// Confirmation for current profile deletion
	if !force {
		shouldPrompt := interactive || (!force && !interactive)
		if shouldPrompt {
			message := fmt.Sprintf("Are you sure you want to delete the current active profile '%s'?", currentProfileName)
			confirmed, err := ui.PromptForConfirmation(message, false)
			if err != nil {
				return err
			}
			if !confirmed {
				fmt.Println("Delete operation cancelled.")
				return nil
			}
		}
	}

	// Delete the current profile
	if err := manager.DeleteProfile(currentProfileName); err != nil {
		return fmt.Errorf("failed to delete current profile: %w", err)
	}

	fmt.Printf("Current profile '%s' deleted successfully!\n", currentProfileName)
	fmt.Println("No profile is currently active. Use 'codex-switch use <profile>' to activate a profile.")

	return nil
}

// handleDeleteSingle handles deletion of a single profile (existing logic)
func handleDeleteSingle(manager *config.Manager, args []string, force, interactive bool) error {
	var profileName string

	// If no profile name provided, enter interactive mode
	if len(args) == 0 {
		profiles, err := manager.ListProfiles()
		if err != nil {
			return fmt.Errorf("failed to list profiles: %w", err)
		}

		if len(profiles) == 0 {
			fmt.Println("No profiles found. Use 'codex-switch new' to create your first profile.")
			return nil
		}

		// Get current profile for display purposes
		currentProfileName, _ := manager.GetCurrentProfileName()

		// Create display options with indicators and default to current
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

		// Prompt user to select a profile
		label := "Select profile to remove"
		if currentProfileName != "" {
			label += " (current: " + currentProfileName + ")"
		}

		selectedDisplay, err := ui.PromptForSelection(label, displayOptions, defaultIndex)
		if err != nil {
			return fmt.Errorf("failed to select profile: %w", err)
		}

		// Find the corresponding profile name
		for i, display := range displayOptions {
			if display == selectedDisplay {
				profileName = profileNames[i]
				break
			}
		}
	} else {
		profileName = args[0]
	}

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Check if this is the current profile
	currentProfile, _ := manager.GetCurrentProfileName()
	isCurrentProfile := currentProfile == profileName

	// Confirmation logic
	if !force {
		// Always prompt if interactive flag is set, or if neither force nor interactive is set (default behavior)
		shouldPrompt := interactive || (!force && !interactive)

		if shouldPrompt {
			message := fmt.Sprintf("Are you sure you want to delete profile '%s'?", profileName)
			if isCurrentProfile {
				message += " (This is your current active profile)"
			}

			// Use false as default for safety - user must explicitly confirm deletion
			confirmed, err := ui.PromptForConfirmation(message, false)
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

// handleTemplateRemoval handles deletion of templates
func handleTemplateRemoval(manager *config.Manager, args []string, force, interactive bool) error {
	templateManager := templates.NewManager(manager.GetTemplatesDir())
	if err := templateManager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize templates: %w", err)
	}

	var templateName string

	if len(args) > 0 {
		templateName = args[0]
	} else {
		// Interactive template selection
		availableTemplates, err := templateManager.ListTemplates()
		if err != nil {
			return fmt.Errorf("failed to list templates: %w", err)
		}

		if len(availableTemplates) == 0 {
			fmt.Println("No custom templates found to delete.")
			return nil
		}

		// Filter out builtin templates (they cannot be deleted)
		var customTemplates []templates.Template
		builtinNames := templates.GetBuiltinTemplateNames()
		for _, tmpl := range availableTemplates {
			isBuiltin := false
			for _, builtinName := range builtinNames {
				if tmpl.Name == builtinName {
					isBuiltin = true
					break
				}
			}
			if !isBuiltin {
				customTemplates = append(customTemplates, tmpl)
			}
		}

		if len(customTemplates) == 0 {
			fmt.Println("No custom templates found to delete. Builtin templates cannot be deleted.")
			return nil
		}

		// Create display options with descriptions
		var displayOptions []string
		var templateNames []string
		for _, tmpl := range customTemplates {
			displayName := tmpl.Name
			if tmpl.Description != "" {
				displayName += " - " + tmpl.Description
			}
			displayOptions = append(displayOptions, displayName)
			templateNames = append(templateNames, tmpl.Name)
		}

		// Prompt user to select a template
		selectedDisplay, err := ui.PromptForSelection("Select template to remove", displayOptions, 0)
		if err != nil {
			return fmt.Errorf("failed to select template: %w", err)
		}

		// Find the corresponding template name
		for i, display := range displayOptions {
			if display == selectedDisplay {
				templateName = templateNames[i]
				break
			}
		}
	}

	// Validate template name
	if templateName == "" {
		return fmt.Errorf("template name cannot be empty")
	}

	// Check if template exists
	if !templateManager.TemplateExists(templateName) {
		return fmt.Errorf("template '%s' does not exist", templateName)
	}

	// Check if it's a builtin template (prevent deletion)
	builtinNames := templates.GetBuiltinTemplateNames()
	for _, builtinName := range builtinNames {
		if templateName == builtinName {
			return fmt.Errorf("cannot delete builtin template '%s'", templateName)
		}
	}

	// Confirmation logic
	if !force {
		// Always prompt if interactive flag is set, or if neither force nor interactive is set (default behavior)
		shouldPrompt := interactive || (!force && !interactive)

		if shouldPrompt {
			message := fmt.Sprintf("Are you sure you want to delete template '%s'?", templateName)

			// Use false as default for safety - user must explicitly confirm deletion
			confirmed, err := ui.PromptForConfirmation(message, false)
			if err != nil {
				return err
			}

			if !confirmed {
				fmt.Println("Delete operation cancelled.")
				return nil
			}
		}
	}

	// Delete the template
	if err := templateManager.DeleteTemplate(templateName); err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	fmt.Printf("Template '%s' deleted successfully!\n", templateName)

	return nil
}
