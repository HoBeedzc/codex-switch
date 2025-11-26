package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/templates"
	"github.com/HoBeedzc/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit [profile-name]",
	Short: "Edit a profile configuration or template",
	Long: `Edit the configuration of a specific profile or template using your default editor. 
	
Use -t/--template to edit templates:
- If template exists: edit the existing template
- If template doesn't exist: create new template based on 'default' template, then edit

Use -c/--current to edit the currently active profile:
- Edit the currently active profile configuration
- Automatically apply changes and make them effective immediately
- No need to run 'use' command after editing

Examples:
  codex-switch edit myprofile        # Edit profile 'myprofile'
  codex-switch edit -c               # Edit current active profile and apply changes immediately
  codex-switch edit -t mytemplate    # Edit template 'mytemplate' (create if not exists)
  codex-switch edit -t default       # Edit the built-in default template (creates custom copy)

If no name is provided, you'll be prompted to select one.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runEdit,
}

func init() {
	rootCmd.AddCommand(editCmd)

	editCmd.Flags().StringP("editor", "e", "", "Editor to use (overrides $EDITOR)")
	editCmd.Flags().BoolP("template", "t", false, "Edit template instead of profile")
	editCmd.Flags().BoolP("current", "c", false, "Edit current active profile and apply changes immediately")
}

func runEdit(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	// Check flags
	isTemplate, _ := cmd.Flags().GetBool("template")
	isCurrent, _ := cmd.Flags().GetBool("current")

	// Validate flag combinations
	if isTemplate && isCurrent {
		return fmt.Errorf("cannot use --template and --current flags together")
	}

	if isCurrent && len(args) > 0 {
		return fmt.Errorf("cannot specify profile name when using --current flag")
	}

	if isTemplate {
		return runEditTemplate(cmd, args, manager)
	} else if isCurrent {
		return runEditCurrentProfile(cmd, manager)
	} else {
		return runEditProfile(cmd, args, manager)
	}
}

func runEditProfile(cmd *cobra.Command, args []string, manager *config.Manager) error {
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

	// Get profile file path
	profilePath := fmt.Sprintf("%s/%s.yaml", manager.GetProfilesDir(), profileName)

	// Edit the file
	if err := editFile(cmd, profilePath); err != nil {
		return err
	}

	// Validate the edited profile
	_, err := manager.LoadProfile(profileName)
	if err != nil {
		fmt.Printf("Warning: Profile validation failed: %v\n", err)

		retry, err := ui.PromptForConfirmation("Do you want to edit again?", true)
		if err != nil {
			return err
		}

		if retry {
			return runEditProfile(cmd, []string{profileName}, manager)
		}
		return nil
	}

	// Check if the edited profile is currently active
	currentProfileName, err := manager.GetCurrentProfileName()
	if err == nil && currentProfileName == profileName {
		// This is the currently active profile, apply changes immediately
		ui.Info(fmt.Sprintf("Applying changes for active profile '%s'...", profileName))

		configApplier, err := config.NewConfigurationApplier(manager)
		if err != nil {
			return fmt.Errorf("failed to create configuration applier: %w", err)
		}

		if err := configApplier.ApplyProfile(profileName); err != nil {
			return fmt.Errorf("failed to apply configuration changes: %w", err)
		}

		ui.Success(fmt.Sprintf("Profile '%s' updated and applied successfully!", profileName))
		ui.Info("Configuration changes are now effective.")
	} else {
		fmt.Printf("Profile '%s' updated successfully!\n", profileName)
	}

	return nil
}

func runEditCurrentProfile(cmd *cobra.Command, manager *config.Manager) error {
	// Get current profile name
	currentProfileName, err := manager.GetCurrentProfileName()
	if err != nil {
		return fmt.Errorf("failed to get current profile: %w", err)
	}

	if currentProfileName == "" {
		return fmt.Errorf("no profile is currently active. Use 'codex-switch use <profile>' to switch to a profile first")
	}

	// Check if profile exists
	if !manager.ProfileExists(currentProfileName) {
		return fmt.Errorf("current profile '%s' does not exist", currentProfileName)
	}

	// Get profile file path
	profilePath := fmt.Sprintf("%s/%s.yaml", manager.GetProfilesDir(), currentProfileName)

	ui.Info(fmt.Sprintf("Editing current profile '%s'...", currentProfileName))

	// Edit the file
	if err := editFile(cmd, profilePath); err != nil {
		return err
	}

	// Validate the edited profile
	_, err = manager.LoadProfile(currentProfileName)
	if err != nil {
		fmt.Printf("Warning: Profile validation failed: %v\n", err)

		retry, err := ui.PromptForConfirmation("Do you want to edit again?", true)
		if err != nil {
			return err
		}

		if retry {
			return runEditCurrentProfile(cmd, manager)
		}
		return nil
	}

	// Apply the configuration changes immediately
	configApplier, err := config.NewConfigurationApplier(manager)
	if err != nil {
		return fmt.Errorf("failed to create configuration applier: %w", err)
	}

	if err := configApplier.ApplyProfile(currentProfileName); err != nil {
		return fmt.Errorf("failed to apply configuration changes: %w", err)
	}

	ui.Success(fmt.Sprintf("Profile '%s' updated and applied successfully!", currentProfileName))
	ui.Info("Configuration changes are now effective.")

	return nil
}

func runEditTemplate(cmd *cobra.Command, args []string, manager *config.Manager) error {
	templateManager := templates.NewManager(manager.GetTemplatesDir())
	if err := templateManager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize templates: %w", err)
	}

	var templateName string

	if len(args) > 0 {
		templateName = args[0]
	} else {
		// Prompt for template selection or creation
		existingTemplates, err := templateManager.ListTemplates()
		if err != nil {
			return fmt.Errorf("failed to list templates: %w", err)
		}

		var templateNames []string
		for _, tmpl := range existingTemplates {
			templateNames = append(templateNames, tmpl.Name)
		}

		// Add option to create new template
		createNewOption := "[Create New Template]"
		templateNames = append(templateNames, createNewOption)

		selectedTemplate, err := ui.PromptForSelection("Select template to edit or create new", templateNames, 0)
		if err != nil {
			return fmt.Errorf("failed to select template: %w", err)
		}

		if selectedTemplate == createNewOption {
			// Create new template option selected
			newTemplateName, err := ui.PromptForString("Enter new template name", "")
			if err != nil {
				return fmt.Errorf("failed to get template name: %w", err)
			}
			templateName = newTemplateName
		} else {
			templateName = selectedTemplate
		}
	}

	// Check if template exists, create if not
	if !templateManager.TemplateExists(templateName) {
		// Create new template based on default
		fmt.Printf("Template '%s' does not exist. Creating based on default template...\n", templateName)
		defaultTemplate, err := templateManager.LoadTemplate("default")
		if err != nil {
			return fmt.Errorf("failed to load default template: %w", err)
		}

		// Create new template
		newTemplate := &templates.Template{
			Name:        templateName,
			Description: "Custom template based on default",
			Config:      defaultTemplate.Config,
			Tags:        []string{"custom"},
		}

		if err := templateManager.SaveTemplate(newTemplate); err != nil {
			return fmt.Errorf("failed to create template '%s': %w", templateName, err)
		}

		fmt.Printf("Template '%s' created successfully.\n", templateName)
	}

	// Get template file path
	templatePath := fmt.Sprintf("%s/%s.yaml", manager.GetTemplatesDir(), templateName)

	// Edit the file
	if err := editFile(cmd, templatePath); err != nil {
		return err
	}

	// Validate the edited template
	_, err := templateManager.LoadTemplate(templateName)
	if err != nil {
		fmt.Printf("Warning: Template validation failed: %v\n", err)

		retry, err := ui.PromptForConfirmation("Do you want to edit again?", true)
		if err != nil {
			return err
		}

		if retry {
			return runEditTemplate(cmd, []string{templateName}, manager)
		}
	} else {
		fmt.Printf("Template '%s' updated successfully!\n", templateName)
	}

	return nil
}

func editFile(cmd *cobra.Command, filePath string) error {
	// Determine editor
	editor, _ := cmd.Flags().GetString("editor")
	if editor == "" {
		editor = os.Getenv("EDITOR")
		if editor == "" {
			editor = "vi" // fallback
		}
	}

	// Open editor
	editorCmd := exec.Command(editor, filePath)
	editorCmd.Stdin = os.Stdin
	editorCmd.Stdout = os.Stdout
	editorCmd.Stderr = os.Stderr

	if err := editorCmd.Run(); err != nil {
		return fmt.Errorf("failed to run editor: %w", err)
	}

	return nil
}
