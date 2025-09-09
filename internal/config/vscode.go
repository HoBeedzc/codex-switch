package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// VSCodeManager handles VSCode settings synchronization
type VSCodeManager struct {
	userSettingsPath string
}

// NewVSCodeManager creates a new VSCode manager
func NewVSCodeManager() (*VSCodeManager, error) {
	settingsPath, err := getVSCodeSettingsPath()
	if err != nil {
		return nil, err
	}

	return &VSCodeManager{
		userSettingsPath: settingsPath,
	}, nil
}

// getVSCodeUserDir returns the platform-specific VSCode User directory
func getVSCodeUserDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	
	var userDir string
	switch runtime.GOOS {
	case "darwin": // macOS
		userDir = filepath.Join(homeDir, "Library", "Application Support", "Code", "User")
	case "linux":
		userDir = filepath.Join(homeDir, ".config", "Code", "User")
	case "windows":
		userDir = filepath.Join(homeDir, "AppData", "Roaming", "Code", "User")
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
	
	return userDir, nil
}

// getVSCodeSettingsPath returns the platform-specific VSCode settings path
func getVSCodeSettingsPath() (string, error) {
	userDir, err := getVSCodeUserDir()
	if err != nil {
		return "", err
	}
	
	settingsPath := filepath.Join(userDir, "settings.json")
	
	// Ensure the directory exists
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create VSCode settings directory: %w", err)
	}

	return settingsPath, nil
}

// ApplySettings applies the codex-switch managed settings to VSCode
func (vm *VSCodeManager) ApplySettings(vscodeConfig *VSCodeConfig) error {
	// Load existing settings
	currentSettings, err := vm.loadCurrentSettings()
	if err != nil {
		currentSettings = make(map[string]interface{})
	}

	// Apply new codex-switch specific settings
	if vscodeConfig.APIBase != "" {
		currentSettings["chatgpt.apiBase"] = vscodeConfig.APIBase
	}

	if vscodeConfig.Config != nil {
		currentSettings["chatgpt.config"] = vscodeConfig.Config
	}

	// Add metadata to track codex-switch managed settings
	managedKeys := []string{"chatgpt.apiBase", "chatgpt.config"}
	currentSettings["codex-switch.managedKeys"] = managedKeys
	currentSettings["codex-switch.version"] = "1.0.0"

	// Write updated settings
	return vm.writeSettings(currentSettings)
}

// RestoreSettings removes codex-switch managed settings
func (vm *VSCodeManager) RestoreSettings() error {
	currentSettings, err := vm.loadCurrentSettings()
	if err != nil {
		return fmt.Errorf("failed to load current settings: %w", err)
	}

	// Get managed keys
	managedKeysInterface, exists := currentSettings["codex-switch.managedKeys"]
	if !exists {
		return nil // Nothing to restore
	}

	managedKeys, ok := managedKeysInterface.([]interface{})
	if !ok {
		return fmt.Errorf("invalid managed keys format")
	}

	// Remove managed keys
	for _, keyInterface := range managedKeys {
		if key, ok := keyInterface.(string); ok {
			delete(currentSettings, key)
		}
	}

	// Remove metadata
	delete(currentSettings, "codex-switch.managedKeys")
	delete(currentSettings, "codex-switch.version")

	return vm.writeSettings(currentSettings)
}

// GetManagedSettings returns the current codex-switch managed settings
func (vm *VSCodeManager) GetManagedSettings() (*VSCodeConfig, error) {
	currentSettings, err := vm.loadCurrentSettings()
	if err != nil {
		return nil, err
	}

	config := &VSCodeConfig{}

	if apiBase, exists := currentSettings["chatgpt.apiBase"]; exists {
		if apiBaseStr, ok := apiBase.(string); ok {
			config.APIBase = apiBaseStr
		}
	}

	if chatConfig, exists := currentSettings["chatgpt.config"]; exists {
		if chatConfigMap, ok := chatConfig.(map[string]interface{}); ok {
			config.Config = chatConfigMap
		}
	}

	return config, nil
}

// IsVSCodeConfigured checks if VSCode has codex-switch managed settings
func (vm *VSCodeManager) IsVSCodeConfigured() bool {
	currentSettings, err := vm.loadCurrentSettings()
	if err != nil {
		return false
	}

	_, exists := currentSettings["codex-switch.managedKeys"]
	return exists
}

// ValidateVSCodeInstallation checks if VSCode is properly installed
func (vm *VSCodeManager) ValidateVSCodeInstallation() error {
	// Check if settings directory exists
	settingsDir := filepath.Dir(vm.userSettingsPath)
	if _, err := os.Stat(settingsDir); os.IsNotExist(err) {
		return fmt.Errorf("VSCode user settings directory not found at %s. Is VSCode installed?", settingsDir)
	}

	return nil
}

// loadCurrentSettings loads the current VSCode settings
func (vm *VSCodeManager) loadCurrentSettings() (map[string]interface{}, error) {
	if _, err := os.Stat(vm.userSettingsPath); os.IsNotExist(err) {
		return make(map[string]interface{}), nil
	}

	data, err := os.ReadFile(vm.userSettingsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read settings file: %w", err)
	}

	// Handle empty file
	if len(strings.TrimSpace(string(data))) == 0 {
		return make(map[string]interface{}), nil
	}

	var settings map[string]interface{}
	if err := json.Unmarshal(data, &settings); err != nil {
		return nil, fmt.Errorf("failed to parse settings JSON: %w", err)
	}

	return settings, nil
}

// writeSettings writes settings to VSCode settings.json
func (vm *VSCodeManager) writeSettings(settings map[string]interface{}) error {
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	return os.WriteFile(vm.userSettingsPath, data, 0644)
}

// GetSettingsPreview returns a preview of what settings would be applied
func (vm *VSCodeManager) GetSettingsPreview(vscodeConfig *VSCodeConfig) (string, error) {
	preview := make(map[string]interface{})

	if vscodeConfig.APIBase != "" {
		preview["chatgpt.apiBase"] = vscodeConfig.APIBase
	}

	if vscodeConfig.Config != nil {
		preview["chatgpt.config"] = vscodeConfig.Config
	}

	data, err := json.MarshalIndent(preview, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to create preview: %w", err)
	}

	return string(data), nil
}
