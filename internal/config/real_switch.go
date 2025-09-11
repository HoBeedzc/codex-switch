package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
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


// ExtendedConfig extends the base config with real switching capabilities
type ExtendedConfig struct {
	Config      `yaml:",inline"`
	CodexConfig *CodexConfig `yaml:"codex_config,omitempty"`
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
	manager  *Manager
	codexDir string
}

// NewConfigurationApplier creates a new configuration applier
func NewConfigurationApplier(manager *Manager) (*ConfigurationApplier, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	codexDir := filepath.Join(homeDir, ".codex")

	ca := &ConfigurationApplier{
		manager:  manager,
		codexDir: codexDir,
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

	return nil
}

// convertToExtendedConfig converts a Profile to ExtendedConfig
func (ca *ConfigurationApplier) convertToExtendedConfig(profile *Profile) (*ExtendedConfig, error) {
	extended := &ExtendedConfig{
		Config: profile.Config,
	}

	// Extract codex config if present in plugin configuration
	if profile.Config.PluginConfiguration != nil {
		if codexData, exists := profile.Config.PluginConfiguration["codex_config"]; exists {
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

	return extended, nil
}

// applyCodexConfig applies codex configuration to actual files
func (ca *ConfigurationApplier) applyCodexConfig(config *ExtendedConfig) error {
	// Ensure .codex directory exists with secure permissions
	if err := os.MkdirAll(ca.codexDir, 0700); err != nil {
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
	// Use secure permissions for auth.json as it contains API keys
	if err := os.WriteFile(authPath, authBytes, 0600); err != nil {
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

	// Use TOML encoder for safe generation
	var buf bytes.Buffer
	encoder := toml.NewEncoder(&buf)
	if err := encoder.Encode(tomlConfig); err != nil {
		return fmt.Errorf("failed to encode TOML: %w", err)
	}

	configPath := filepath.Join(ca.codexDir, "config.toml")
	if err := os.WriteFile(configPath, buf.Bytes(), 0644); err != nil {
		return fmt.Errorf("failed to write config.toml: %w", err)
	}

	return nil
}

// ClearCodexConfig removes all codex configuration files
func (ca *ConfigurationApplier) ClearCodexConfig() error {
	var errs []error

	// Remove auth.json
	authPath := filepath.Join(ca.codexDir, "auth.json")
	if err := os.Remove(authPath); err != nil && !os.IsNotExist(err) {
		errs = append(errs, fmt.Errorf("failed to remove auth.json: %w", err))
	}

	// Remove config.toml
	configPath := filepath.Join(ca.codexDir, "config.toml")
	if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
		errs = append(errs, fmt.Errorf("failed to remove config.toml: %w", err))
	}

	// Return combined errors if any occurred
	if len(errs) > 0 {
		return fmt.Errorf("failed to clear some configs: %v", errs)
	}

	return nil
}

