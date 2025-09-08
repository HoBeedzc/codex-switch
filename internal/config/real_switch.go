package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// CodexConfig represents the codex-specific configuration
type CodexConfig struct {
	ConfigName             string `yaml:"config_name,omitempty" toml:"config_name,omitempty"`
	ModelProvider          string `yaml:"model_provider,omitempty" toml:"model_provider,omitempty"`
	Model                  string `yaml:"model,omitempty" toml:"model,omitempty"`
	ModelReasoningEffort   string `yaml:"model_reasoning_effort,omitempty" toml:"model_reasoning_effort,omitempty"`
	WireAPI                string `yaml:"wire_api,omitempty" toml:"wire_api,omitempty"`
	EnvKey                 string `yaml:"env_key,omitempty" toml:"env_key,omitempty"`
	BaseURL                string `yaml:"base_url,omitempty" toml:"base_url,omitempty"`
	DisableResponseStorage bool   `yaml:"disable_response_storage,omitempty" toml:"disable_response_storage,omitempty"`
}

// VSCodeConfig represents VSCode-specific settings
type VSCodeConfig struct {
	APIBase string                 `json:"chatgpt.apiBase,omitempty"`
	Config  map[string]interface{} `json:"chatgpt.config,omitempty"`
}

// ExtendedConfig extends the base config with real switching capabilities
type ExtendedConfig struct {
	Config       `yaml:",inline"`
	CodexConfig  *CodexConfig  `yaml:"codex_config,omitempty"`
	VSCodeConfig *VSCodeConfig `yaml:"vscode_config,omitempty"`
}

// CodexAuthJSON represents the structure of ~/.codex/auth.json
type CodexAuthJSON struct {
	OpenAIAPIKey string `json:"OPENAI_API_KEY,omitempty"`
}

// CodexConfigTOML represents the structure of ~/.codex/config.toml
type CodexConfigTOML struct {
	ModelProvider          string                   `toml:"model_provider"`
	Model                  string                   `toml:"model"`
	ModelReasoningEffort   string                   `toml:"model_reasoning_effort"`
	DisableResponseStorage bool                     `toml:"disable_response_storage"`
	ModelProviders         map[string]CodexProvider `toml:"model_providers"`
}

// CodexProvider represents a model provider configuration
type CodexProvider struct {
	Name    string `toml:"name"`
	BaseURL string `toml:"base_url"`
	WireAPI string `toml:"wire_api"`
	EnvKey  string `toml:"env_key"`
}

// ConfigurationApplier handles applying configuration profiles to external systems
type ConfigurationApplier struct {
	manager   *Manager
	codexDir  string
	vsCodeDir string
}

// NewConfigurationApplier creates a new configuration applier
func NewConfigurationApplier(manager *Manager) (*ConfigurationApplier, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	codexDir := filepath.Join(homeDir, ".codex")
	vsCodeDir := filepath.Join(homeDir, "Library", "Application Support", "Code", "User")

	// On Linux/Windows, VSCode settings are in different locations
	if _, err := os.Stat(vsCodeDir); os.IsNotExist(err) {
		// Try Linux location
		vsCodeDir = filepath.Join(homeDir, ".config", "Code", "User")
		if _, err := os.Stat(vsCodeDir); os.IsNotExist(err) {
			// Try Windows location
			vsCodeDir = filepath.Join(homeDir, "AppData", "Roaming", "Code", "User")
		}
	}

	ca := &ConfigurationApplier{
		manager:   manager,
		codexDir:  codexDir,
		vsCodeDir: vsCodeDir,
	}

	return ca, nil
}

// ApplyProfile applies the specified profile's configuration to external systems
func (ca *ConfigurationApplier) ApplyProfile(profileName string) error {
	// Load the profile
	profile, err := ca.manager.LoadProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load profile: %w", err)
	}

	// Convert to extended config format
	extendedConfig, err := ca.convertToExtendedConfig(profile)
	if err != nil {
		return fmt.Errorf("failed to convert profile to extended config: %w", err)
	}

	// Apply Codex configurations
	if extendedConfig.CodexConfig != nil {
		if err := ca.applyCodexConfig(extendedConfig); err != nil {
			return fmt.Errorf("failed to apply codex config: %w", err)
		}
	}

	// Apply VSCode configurations
	if extendedConfig.VSCodeConfig != nil {
		if err := ca.applyVSCodeConfig(extendedConfig); err != nil {
			return fmt.Errorf("failed to apply vscode config: %w", err)
		}
	}

	return nil
}

// convertToExtendedConfig converts a Profile to ExtendedConfig
func (ca *ConfigurationApplier) convertToExtendedConfig(profile *Profile) (*ExtendedConfig, error) {
	extended := &ExtendedConfig{
		Config: profile.Config,
	}

	// Extract codex config if present in workspace settings or plugin configuration
	if profile.Config.WorkspaceSettings != nil {
		if codexData, exists := profile.Config.WorkspaceSettings["codex_config"]; exists {
			if codexMap, ok := codexData.(map[string]interface{}); ok {
				codexConfig := &CodexConfig{}
				// Convert map to struct
				if val, ok := codexMap["config_name"].(string); ok {
					codexConfig.ConfigName = val
				}
				if val, ok := codexMap["model_provider"].(string); ok {
					codexConfig.ModelProvider = val
				}
				if val, ok := codexMap["model"].(string); ok {
					codexConfig.Model = val
				}
				if val, ok := codexMap["model_reasoning_effort"].(string); ok {
					codexConfig.ModelReasoningEffort = val
				}
				if val, ok := codexMap["wire_api"].(string); ok {
					codexConfig.WireAPI = val
				}
				if val, ok := codexMap["env_key"].(string); ok {
					codexConfig.EnvKey = val
				}
				if val, ok := codexMap["base_url"].(string); ok {
					codexConfig.BaseURL = val
				}
				if val, ok := codexMap["disable_response_storage"].(bool); ok {
					codexConfig.DisableResponseStorage = val
				}
				extended.CodexConfig = codexConfig
			}
		}
	}

	// Fallback: Create default codex config from basic profile data if none exists
	if extended.CodexConfig == nil {
		extended.CodexConfig = &CodexConfig{
			ConfigName:             profile.Name,     // Use profile name as config_name
			ModelProvider:          profile.Name,     // Use profile name as model_provider
			Model:                  "gpt-5",          // Default model
			ModelReasoningEffort:   "medium",         // Default reasoning effort
			WireAPI:                "responses",      // Default wire API
			EnvKey:                 "OPENAI_API_KEY", // Default env key
			BaseURL:                profile.Config.BaseURL,
			DisableResponseStorage: true, // Set disable_response_storage to true
		}
	}

	// Extract VSCode config
	if profile.Config.PluginConfiguration != nil {
		if vscodeData, exists := profile.Config.PluginConfiguration["vscode_config"]; exists {
			if vscodeMap, ok := vscodeData.(map[string]interface{}); ok {
				vscodeConfig := &VSCodeConfig{}
				if apiBase, ok := vscodeMap["chatgpt.apiBase"].(string); ok {
					vscodeConfig.APIBase = apiBase
				}
				if config, ok := vscodeMap["chatgpt.config"].(map[string]interface{}); ok {
					vscodeConfig.Config = config
				}
				extended.VSCodeConfig = vscodeConfig
			}
		}
	}

	return extended, nil
}

// applyCodexConfig applies codex configuration to actual files
func (ca *ConfigurationApplier) applyCodexConfig(config *ExtendedConfig) error {
	// Ensure .codex directory exists
	if err := os.MkdirAll(ca.codexDir, 0755); err != nil {
		return fmt.Errorf("failed to create .codex directory: %w", err)
	}

	// Create auth.json
	authData := CodexAuthJSON{
		OpenAIAPIKey: config.APIKey,
	}
	authBytes, err := json.MarshalIndent(authData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal auth.json: %w", err)
	}

	authPath := filepath.Join(ca.codexDir, "auth.json")
	if err := os.WriteFile(authPath, authBytes, 0644); err != nil {
		return fmt.Errorf("failed to write auth.json: %w", err)
	}

	// Create config.toml
	tomlConfig := CodexConfigTOML{
		ModelProvider:          config.CodexConfig.ModelProvider,
		Model:                  config.CodexConfig.Model,
		ModelReasoningEffort:   config.CodexConfig.ModelReasoningEffort,
		DisableResponseStorage: config.CodexConfig.DisableResponseStorage,
		ModelProviders: map[string]CodexProvider{
			config.CodexConfig.ModelProvider: {
				Name:    config.CodexConfig.ConfigName, // Use config_name instead of model_provider for name
				BaseURL: config.BaseURL,
				WireAPI: config.CodexConfig.WireAPI,
				EnvKey:  config.CodexConfig.EnvKey,
			},
		},
	}

	// Convert to TOML format manually since we need specific formatting
	tomlContent := fmt.Sprintf(`model_provider = "%s"
model = "%s"
model_reasoning_effort = "%s"
disable_response_storage = %t

[model_providers.%s]
name = "%s"
base_url = "%s"
wire_api = "%s"
env_key = "%s"
`,
		tomlConfig.ModelProvider,
		tomlConfig.Model,
		tomlConfig.ModelReasoningEffort,
		tomlConfig.DisableResponseStorage,
		tomlConfig.ModelProvider,
		tomlConfig.ModelProviders[config.CodexConfig.ModelProvider].Name,
		tomlConfig.ModelProviders[config.CodexConfig.ModelProvider].BaseURL,
		tomlConfig.ModelProviders[config.CodexConfig.ModelProvider].WireAPI,
		tomlConfig.ModelProviders[config.CodexConfig.ModelProvider].EnvKey,
	)

	configPath := filepath.Join(ca.codexDir, "config.toml")
	if err := os.WriteFile(configPath, []byte(tomlContent), 0644); err != nil {
		return fmt.Errorf("failed to write config.toml: %w", err)
	}

	return nil
}

// applyVSCodeConfig applies VSCode configuration
func (ca *ConfigurationApplier) applyVSCodeConfig(config *ExtendedConfig) error {
	settingsPath := filepath.Join(ca.vsCodeDir, "settings.json")

	// Read existing settings
	var settings map[string]interface{}
	if data, err := os.ReadFile(settingsPath); err == nil {
		if err := json.Unmarshal(data, &settings); err != nil {
			settings = make(map[string]interface{})
		}
	} else {
		settings = make(map[string]interface{})
	}

	// Update with new config
	if config.VSCodeConfig.APIBase != "" {
		settings["chatgpt.apiBase"] = config.VSCodeConfig.APIBase
	}
	if config.VSCodeConfig.Config != nil {
		settings["chatgpt.config"] = config.VSCodeConfig.Config
	}

	// Write back to file
	settingsBytes, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings.json: %w", err)
	}

	// Ensure VSCode user directory exists
	if err := os.MkdirAll(ca.vsCodeDir, 0755); err != nil {
		return fmt.Errorf("failed to create VSCode directory: %w", err)
	}

	if err := os.WriteFile(settingsPath, settingsBytes, 0644); err != nil {
		return fmt.Errorf("failed to write settings.json: %w", err)
	}

	return nil
}
