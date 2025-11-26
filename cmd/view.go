package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/templates"
	"github.com/HoBeedzc/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var viewCmd = &cobra.Command{
	Use:   "view [profile-name]",
	Short: "View profile configuration",
	Long:  `View the configuration of a specific profile. If no profile name is provided, you'll be prompted to select one.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runView,
}

func init() {
	rootCmd.AddCommand(viewCmd)

	viewCmd.Flags().BoolP("raw", "r", false, "Show raw YAML file content")
	viewCmd.Flags().BoolP("current", "c", false, "Show currently active profile")
	viewCmd.Flags().BoolP("interact", "i", false, "Enter interactive profile selection mode")
	viewCmd.Flags().BoolP("template", "t", false, "View template instead of profile")
}

func runView(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	rawOutput, _ := cmd.Flags().GetBool("raw")
	showCurrent, _ := cmd.Flags().GetBool("current")
	interactMode, _ := cmd.Flags().GetBool("interact")
	templateFlag, _ := cmd.Flags().GetBool("template")

	if templateFlag {
		return runViewTemplate(cmd, args, manager, rawOutput, interactMode)
	}

	// Handle --current flag
	if showCurrent {
		return showCurrentProfileForView(manager, rawOutput)
	}

	var profileName string

	// If --interact flag is set or no args provided, enter interactive mode
	if interactMode || len(args) == 0 {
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

		selectedProfile, err := ui.PromptForSelection("Select profile to view", profileNames, 0)
		if err != nil {
			return fmt.Errorf("failed to select profile: %w", err)
		}

		profileName = selectedProfile
	} else {
		// Use provided profile name
		profileName = args[0]
	}

	// Check if profile exists
	if !manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' does not exist", profileName)
	}

	// Handle --raw flag
	if rawOutput {
		return showRawProfile(manager, profileName)
	}

	// Load and display profile normally
	profile, err := manager.LoadProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load profile '%s': %w", profileName, err)
	}

	currentProfileName, _ := manager.GetCurrentProfileName()
	isCurrent := currentProfileName == profileName
	printProfile(profile, isCurrent, true)

	return nil
}

func runViewTemplate(cmd *cobra.Command, args []string, manager *config.Manager, rawOutput bool, interactMode bool) error {
	tManager := templates.NewManager(manager.GetTemplatesDir())
	if err := tManager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize template manager: %w", err)
	}

	var templateName string

	if interactMode || len(args) == 0 {
		allTemplates, err := tManager.ListTemplates()
		if err != nil {
			return fmt.Errorf("failed to list templates: %w", err)
		}

		if len(allTemplates) == 0 {
			fmt.Println("No templates found.")
			return nil
		}

		var templateNames []string
		var displayOptions []string
		for _, t := range allTemplates {
			displayName := t.Name
			if tManager.IsBuiltinTemplate(t.Name) {
				displayName += " (built-in)"
			}
			if t.Description != "" {
				displayName += " - " + t.Description
			}
			displayOptions = append(displayOptions, displayName)
			templateNames = append(templateNames, t.Name)
		}

		selectedDisplay, err := ui.PromptForSelection("Select template to view", displayOptions, 0)
		if err != nil {
			return fmt.Errorf("failed to select template: %w", err)
		}

		for i, d := range displayOptions {
			if d == selectedDisplay {
				templateName = templateNames[i]
				break
			}
		}
	} else {
		templateName = args[0]
	}

	if !tManager.TemplateExists(templateName) {
		return fmt.Errorf("template '%s' does not exist", templateName)
	}

	if rawOutput {
		return showRawTemplate(manager, templateName)
	}

	t, err := tManager.LoadTemplate(templateName)
	if err != nil {
		return fmt.Errorf("failed to load template '%s': %w", templateName, err)
	}

	printTemplate(t, true)
	return nil
}

func showCurrentProfileForView(manager *config.Manager, rawOutput bool) error {
	currentProfileName, err := manager.GetCurrentProfileName()
	if err != nil {
		return fmt.Errorf("failed to get current profile: %w", err)
	}

	if currentProfileName == "" {
		fmt.Println("No profile is currently active. Use 'codex-switch use <profile>' to activate a profile.")
		return nil
	}

	if rawOutput {
		return showRawProfile(manager, currentProfileName)
	}

	profile, err := manager.LoadProfile(currentProfileName)
	if err != nil {
		return fmt.Errorf("failed to load current profile: %w", err)
	}

	printProfile(profile, true, true)
	return nil
}

func showRawProfile(manager *config.Manager, profileName string) error {
	configDir := manager.GetConfigDir()
	profilePath := filepath.Join(configDir, config.ProfilesDirName, profileName+".yaml")

	file, err := os.Open(profilePath)
	if err != nil {
		return fmt.Errorf("failed to open profile file: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(os.Stdout, file)
	if err != nil {
		return fmt.Errorf("failed to read profile file: %w", err)
	}

	return nil
}

func showRawTemplate(manager *config.Manager, templateName string) error {
	configDir := manager.GetConfigDir()
	templatePath := filepath.Join(configDir, config.TemplatesDirName, templateName+".yaml")

	file, err := os.Open(templatePath)
	if err != nil {
		return fmt.Errorf("failed to open template file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(os.Stdout, file); err != nil {
		return fmt.Errorf("failed to read template file: %w", err)
	}
	return nil
}

func printTemplate(t *templates.Template, verbose bool) {
	blue := color.New(color.FgBlue).SprintFunc()
	yellow := color.New(color.FgYellow).SprintFunc()
	gray := color.New(color.FgHiBlack).SprintFunc()

	fmt.Printf("Template: %s\n", blue(t.Name))
	if t.Description != "" {
		fmt.Printf("Description: %s\n", t.Description)
	}
	if verbose && len(t.Tags) > 0 {
		fmt.Printf("Tags: %s\n", yellow(fmt.Sprintf("%v", t.Tags)))
	}

	fmt.Println("\nConfiguration:")
	if t.Config.APIKey != "" {
		fmt.Printf("  API Key: %s\n", maskAPIKey(t.Config.APIKey))
	} else {
		fmt.Printf("  API Key: %s\n", gray("(not set)"))
	}

	if t.Config.BaseURL != "" {
		fmt.Printf("  Base URL: %s\n", t.Config.BaseURL)
	} else {
		fmt.Printf("  Base URL: %s\n", gray("(not set)"))
	}

	if t.Config.Model != "" {
		fmt.Printf("  Model: %s\n", t.Config.Model)
	} else {
		fmt.Printf("  Model: %s\n", gray("(not set)"))
	}

	if t.Config.ModelReasoningEffort != "" {
		fmt.Printf("  Reasoning Effort: %s\n", t.Config.ModelReasoningEffort)
	}

	if t.Config.DisableResponseStorage {
		fmt.Printf("  Disable Response Storage: %s\n", yellow("true"))
	}
}
