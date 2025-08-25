package cmd

import (
	"fmt"
	"strings"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/templates"
	"github.com/hobee/codex-switch/internal/ui"
	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new [profile-name]",
	Short: "Create a new profile",
	Long:  `Create a new Codex configuration profile. You can specify the name as an argument or be prompted for it.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runNew,
}

func init() {
	rootCmd.AddCommand(newCmd)

	newCmd.Flags().StringP("description", "d", "", "Profile description")
	newCmd.Flags().StringP("template", "t", "", "Template to use (basic, advanced, custom)")
	newCmd.Flags().BoolP("empty", "e", false, "Create empty profile")
	newCmd.Flags().BoolP("interactive", "i", false, "Interactive mode")
	newCmd.Flags().StringP("model", "m", "", "Codex model to use")
	newCmd.Flags().String("api-key", "", "API key")
	newCmd.Flags().String("base-url", "", "Base URL for API")
	newCmd.Flags().Int("max-tokens", 0, "Maximum tokens")
	newCmd.Flags().Float64("temperature", 0, "Temperature setting")
	newCmd.Flags().StringSlice("tags", []string{}, "Tags for the profile")
}

func runNew(cmd *cobra.Command, args []string) error {
	manager, err := config.NewManager()
	if err != nil {
		return fmt.Errorf("failed to initialize config manager: %w", err)
	}

	if err := manager.Initialize(); err != nil {
		return fmt.Errorf("failed to initialize config directory: %w", err)
	}

	// Get profile name
	var profileName string
	if len(args) > 0 {
		profileName = args[0]
	} else {
		profileName, err = ui.PromptForString("Profile name", "")
		if err != nil {
			return fmt.Errorf("failed to get profile name: %w", err)
		}
	}

	// Validate profile name
	if strings.TrimSpace(profileName) == "" {
		return fmt.Errorf("profile name cannot be empty")
	}

	profileName = strings.TrimSpace(profileName)

	// Check if profile already exists
	if manager.ProfileExists(profileName) {
		return fmt.Errorf("profile '%s' already exists", profileName)
	}

	// Get flags
	description, _ := cmd.Flags().GetString("description")
	templateName, _ := cmd.Flags().GetString("template")
	empty, _ := cmd.Flags().GetBool("empty")
	interactive, _ := cmd.Flags().GetBool("interactive")
	model, _ := cmd.Flags().GetString("model")
	apiKey, _ := cmd.Flags().GetString("api-key")
	baseURL, _ := cmd.Flags().GetString("base-url")
	maxTokens, _ := cmd.Flags().GetInt("max-tokens")
	temperature, _ := cmd.Flags().GetFloat64("temperature")
	tags, _ := cmd.Flags().GetStringSlice("tags")

	// Create profile
	profile := &config.Profile{
		Name:        profileName,
		Description: description,
		Tags:        tags,
	}

	// Handle empty profile
	if empty {
		profile.Config = config.Config{}
	} else if templateName != "" {
		// Load from template
		templateConfig, err := loadTemplate(manager, templateName)
		if err != nil {
			return fmt.Errorf("failed to load template: %w", err)
		}
		profile.Config = *templateConfig
	} else {
		// Start with default config
		profile.Config = manager.GetEmptyConfig()
	}

	// Apply command line overrides
	if model != "" {
		profile.Config.Model = model
	}
	if apiKey != "" {
		profile.Config.APIKey = apiKey
	}
	if baseURL != "" {
		profile.Config.BaseURL = baseURL
	}
	if maxTokens > 0 {
		profile.Config.MaxTokens = maxTokens
	}
	if temperature > 0 {
		profile.Config.Temperature = temperature
	}

	// Interactive mode
	if interactive || (description == "" && !cmd.Flags().Changed("description")) {
		if err := runInteractiveCreation(profile); err != nil {
			return fmt.Errorf("interactive creation failed: %w", err)
		}
	}

	// Save profile
	if err := manager.SaveProfile(profile); err != nil {
		return fmt.Errorf("failed to save profile: %w", err)
	}

	fmt.Printf("Profile '%s' created successfully!\n", profileName)

	// Ask if user wants to switch to this profile
	if !empty {
		switchNow, err := ui.PromptForConfirmation("Switch to this profile now?", false)
		if err == nil && switchNow {
			if err := manager.SetCurrentProfile(profileName); err != nil {
				fmt.Printf("Warning: Failed to switch to new profile: %v\n", err)
			} else {
				fmt.Printf("Switched to profile '%s'\n", profileName)
			}
		}
	}

	return nil
}

func loadTemplate(manager *config.Manager, templateName string) (*config.Config, error) {
	// Load from template system
	templatesDir := manager.GetTemplatesDir()
	templateManager := templates.NewManager(templatesDir)

	if err := templateManager.Initialize(); err != nil {
		return nil, fmt.Errorf("failed to initialize templates: %w", err)
	}

	template, err := templateManager.LoadTemplate(templateName)
	if err != nil {
		return nil, fmt.Errorf("failed to load template '%s': %w", templateName, err)
	}

	return &template.Config, nil
}

func runInteractiveCreation(profile *config.Profile) error {
	var err error

	// Description
	if profile.Description == "" {
		profile.Description, err = ui.PromptForString("Description (optional)", "")
		if err != nil {
			return err
		}
	}

	// Model
	if profile.Config.Model == "" {
		models := []string{
			"codex-davinci-002",
			"codex-cushman-001",
			"gpt-3.5-turbo",
			"gpt-4",
		}
		selectedModel, err := ui.PromptForSelection("Select model", models, 0)
		if err != nil {
			return err
		}
		profile.Config.Model = selectedModel
	}

	// API Key
	if profile.Config.APIKey == "" {
		apiKey, err := ui.PromptForString("API Key (optional)", "")
		if err != nil {
			return err
		}
		profile.Config.APIKey = apiKey
	}

	// Base URL
	if profile.Config.BaseURL == "" {
		baseURL, err := ui.PromptForString("Base URL (optional)", "https://api.openai.com/v1")
		if err != nil {
			return err
		}
		profile.Config.BaseURL = baseURL
	}

	// Max Tokens
	if profile.Config.MaxTokens == 0 {
		maxTokens, err := ui.PromptForInt("Max Tokens", 2048, 1, 4096)
		if err != nil {
			return err
		}
		profile.Config.MaxTokens = maxTokens
	}

	// Temperature
	if profile.Config.Temperature == 0 {
		temperature, err := ui.PromptForFloat("Temperature", 0.7, 0.0, 2.0)
		if err != nil {
			return err
		}
		profile.Config.Temperature = temperature
	}

	// Enable Streaming
	enableStreaming, err := ui.PromptForConfirmation("Enable streaming?", true)
	if err != nil {
		return err
	}
	profile.Config.EnableStreaming = enableStreaming

	return nil
}
