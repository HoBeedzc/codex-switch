package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// CodexConfig represents the codex-specific configuration
type CodexConfig struct {
	ModelProvider        string `yaml:"model_provider,omitempty" toml:"model_provider,omitempty"`
	Model                string `yaml:"model,omitempty" toml:"model,omitempty"`
	ModelReasoningEffort string `yaml:"model_reasoning_effort,omitempty" toml:"model_reasoning_effort,omitempty"`
	WireAPI              string `yaml:"wire_api,omitempty" toml:"wire_api,omitempty"`
	EnvKey               string `yaml:"env_key,omitempty" toml:"env_key,omitempty"`
	BaseURL              string `yaml:"base_url,omitempty" toml:"base_url,omitempty"`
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
	ModelProvider        string                   `toml:"model_provider"`
	Model                string                   `toml:"model"`
	ModelReasoningEffort string                   `toml:"model_reasoning_effort"`
	ModelProviders       map[string]CodexProvider `toml:"model_providers"`
}

// CodexProvider represents a model provider configuration
type CodexProvider struct {
	Name    string `toml:"name"`
	BaseURL string `toml:"base_url"`
	WireAPI string `toml:"wire_api"`
	EnvKey  string `toml:"env_key"`
}

// RealSwitchManager handles actual configuration file switching
type RealSwitchManager struct {
	manager         *Manager
	codexDir        string
	vsCodeDir       string
	configBackupDir string
}

// NewRealSwitchManager creates a new real switch manager
func NewRealSwitchManager(manager *Manager) (*RealSwitchManager, error) {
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

	configBackupDir := filepath.Join(manager.baseDir, "config-backups")

	rsm := &RealSwitchManager{
		manager:         manager,
		codexDir:        codexDir,
		vsCodeDir:       vsCodeDir,
		configBackupDir: configBackupDir,
	}

	// Ensure backup directory exists
	if err := os.MkdirAll(configBackupDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config backup directory: %w", err)
	}

	return rsm, nil
}

// SwitchToProfile performs real configuration switching
func (rsm *RealSwitchManager) SwitchToProfile(profileName string) error {
	// Load the profile
	profile, err := rsm.manager.LoadProfile(profileName)
	if err != nil {
		return fmt.Errorf("failed to load profile: %w", err)
	}

	// Convert to extended config format
	extendedConfig, err := rsm.convertToExtendedConfig(profile)
	if err != nil {
		return fmt.Errorf("failed to convert profile to extended config: %w", err)
	}

	// Backup current configurations
	if err := rsm.backupCurrentConfigs(); err != nil {
		return fmt.Errorf("failed to backup current configs: %w", err)
	}

	// Apply Codex configurations
	if extendedConfig.CodexConfig != nil {
		if err := rsm.applyCodexConfig(extendedConfig); err != nil {
			return fmt.Errorf("failed to apply codex config: %w", err)
		}
	}

	// Apply VSCode configurations
	if extendedConfig.VSCodeConfig != nil {
		if err := rsm.applyVSCodeConfig(extendedConfig); err != nil {
			return fmt.Errorf("failed to apply vscode config: %w", err)
		}
	}

	return nil
}

// convertToExtendedConfig converts a Profile to ExtendedConfig
func (rsm *RealSwitchManager) convertToExtendedConfig(profile *Profile) (*ExtendedConfig, error) {
	extended := &ExtendedConfig{
		Config: profile.Config,
	}

	// Extract codex config if present in workspace settings or plugin configuration
	if profile.Config.WorkspaceSettings != nil {
		if codexData, exists := profile.Config.WorkspaceSettings["codex_config"]; exists {
			if codexMap, ok := codexData.(map[string]interface{}); ok {
				codexConfig := &CodexConfig{}
				// Convert map to struct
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
				extended.CodexConfig = codexConfig
			}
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
func (rsm *RealSwitchManager) applyCodexConfig(config *ExtendedConfig) error {
	// Ensure .codex directory exists
	if err := os.MkdirAll(rsm.codexDir, 0755); err != nil {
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

	authPath := filepath.Join(rsm.codexDir, "auth.json")
	if err := os.WriteFile(authPath, authBytes, 0644); err != nil {
		return fmt.Errorf("failed to write auth.json: %w", err)
	}

	// Create config.toml
	tomlConfig := CodexConfigTOML{
		ModelProvider:        config.CodexConfig.ModelProvider,
		Model:                config.CodexConfig.Model,
		ModelReasoningEffort: config.CodexConfig.ModelReasoningEffort,
		ModelProviders: map[string]CodexProvider{
			config.CodexConfig.ModelProvider: {
				Name:    config.CodexConfig.ModelProvider,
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

[model_providers.%s]
name = "%s"
base_url = "%s"
wire_api = "%s"
env_key = "%s"
`,
		tomlConfig.ModelProvider,
		tomlConfig.Model,
		tomlConfig.ModelReasoningEffort,
		tomlConfig.ModelProvider,
		tomlConfig.ModelProviders[config.CodexConfig.ModelProvider].Name,
		tomlConfig.ModelProviders[config.CodexConfig.ModelProvider].BaseURL,
		tomlConfig.ModelProviders[config.CodexConfig.ModelProvider].WireAPI,
		tomlConfig.ModelProviders[config.CodexConfig.ModelProvider].EnvKey,
	)

	configPath := filepath.Join(rsm.codexDir, "config.toml")
	if err := os.WriteFile(configPath, []byte(tomlContent), 0644); err != nil {
		return fmt.Errorf("failed to write config.toml: %w", err)
	}

	return nil
}

// applyVSCodeConfig applies VSCode configuration
func (rsm *RealSwitchManager) applyVSCodeConfig(config *ExtendedConfig) error {
	settingsPath := filepath.Join(rsm.vsCodeDir, "settings.json")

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
	if err := os.MkdirAll(rsm.vsCodeDir, 0755); err != nil {
		return fmt.Errorf("failed to create VSCode directory: %w", err)
	}

	if err := os.WriteFile(settingsPath, settingsBytes, 0644); err != nil {
		return fmt.Errorf("failed to write settings.json: %w", err)
	}

	return nil
}

// backupCurrentConfigs creates backup of current configurations
func (rsm *RealSwitchManager) backupCurrentConfigs() error {
	timestamp := fmt.Sprintf("%d", time.Now().Unix())
	backupDir := filepath.Join(rsm.configBackupDir, timestamp)

	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	// Backup codex files
	codexFiles := []string{"auth.json", "config.toml"}
	for _, file := range codexFiles {
		srcPath := filepath.Join(rsm.codexDir, file)
		if _, err := os.Stat(srcPath); err == nil {
			destPath := filepath.Join(backupDir, "codex_"+file)
			if err := rsm.copyFile(srcPath, destPath); err != nil {
				return fmt.Errorf("failed to backup %s: %w", file, err)
			}
		}
	}

	// Backup VSCode settings
	vsCodeSettingsPath := filepath.Join(rsm.vsCodeDir, "settings.json")
	if _, err := os.Stat(vsCodeSettingsPath); err == nil {
		destPath := filepath.Join(backupDir, "vscode_settings.json")
		if err := rsm.copyFile(vsCodeSettingsPath, destPath); err != nil {
			return fmt.Errorf("failed to backup vscode settings: %w", err)
		}
	}

	return nil
}

// copyFile copies a file from src to dst
func (rsm *RealSwitchManager) copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

// RestoreBackup restores configuration from a backup
func (rsm *RealSwitchManager) RestoreBackup(timestamp string) error {
	backupDir := filepath.Join(rsm.configBackupDir, timestamp)

	// Restore codex files
	codexFiles := []string{"auth.json", "config.toml"}
	for _, file := range codexFiles {
		backupPath := filepath.Join(backupDir, "codex_"+file)
		if _, err := os.Stat(backupPath); err == nil {
			destPath := filepath.Join(rsm.codexDir, file)
			if err := rsm.copyFile(backupPath, destPath); err != nil {
				return fmt.Errorf("failed to restore %s: %w", file, err)
			}
		}
	}

	// Restore VSCode settings
	backupPath := filepath.Join(backupDir, "vscode_settings.json")
	if _, err := os.Stat(backupPath); err == nil {
		destPath := filepath.Join(rsm.vsCodeDir, "settings.json")
		if err := rsm.copyFile(backupPath, destPath); err != nil {
			return fmt.Errorf("failed to restore vscode settings: %w", err)
		}
	}

	return nil
}

// GetBackupList returns list of available backups
func (rsm *RealSwitchManager) GetBackupList() ([]string, error) {
	entries, err := os.ReadDir(rsm.configBackupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read backup directory: %w", err)
	}

	var backups []string
	for _, entry := range entries {
		if entry.IsDir() {
			backups = append(backups, entry.Name())
		}
	}

	return backups, nil
}
