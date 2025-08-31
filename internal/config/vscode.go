package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// VSCodeManager handles VSCode settings synchronization
type VSCodeManager struct {
	userSettingsPath string
	backupPath       string
}

// NewVSCodeManager creates a new VSCode manager
func NewVSCodeManager() (*VSCodeManager, error) {
	settingsPath, err := getVSCodeSettingsPath()
	if err != nil {
		return nil, err
	}

	homeDir, _ := os.UserHomeDir()
	backupPath := filepath.Join(homeDir, ConfigDirName, "vscode-backups")

	if err := os.MkdirAll(filepath.Dir(backupPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create vscode backup directory: %w", err)
	}

	return &VSCodeManager{
		userSettingsPath: settingsPath,
		backupPath:       backupPath,
	}, nil
}

// getVSCodeSettingsPath returns the platform-specific VSCode settings path
func getVSCodeSettingsPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	var settingsPath string
	switch runtime.GOOS {
	case "darwin": // macOS
		settingsPath = filepath.Join(homeDir, "Library", "Application Support", "Code", "User", "settings.json")
	case "linux":
		settingsPath = filepath.Join(homeDir, ".config", "Code", "User", "settings.json")
	case "windows":
		settingsPath = filepath.Join(homeDir, "AppData", "Roaming", "Code", "User", "settings.json")
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	// Ensure the directory exists
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0755); err != nil {
		return "", fmt.Errorf("failed to create VSCode settings directory: %w", err)
	}

	return settingsPath, nil
}

// ApplySettings applies the codex-switch managed settings to VSCode
func (vm *VSCodeManager) ApplySettings(vscodeConfig *VSCodeConfig) error {
	// Backup current settings
	if err := vm.backupCurrentSettings(); err != nil {
		return fmt.Errorf("failed to backup current settings: %w", err)
	}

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

// backupCurrentSettings creates a backup of current settings
func (vm *VSCodeManager) backupCurrentSettings() error {
	if _, err := os.Stat(vm.userSettingsPath); os.IsNotExist(err) {
		return nil // No settings to backup
	}

	if err := os.MkdirAll(vm.backupPath, 0755); err != nil {
		return fmt.Errorf("failed to create backup directory: %w", err)
	}

	backupFile := filepath.Join(vm.backupPath, fmt.Sprintf("settings_%d.json", time.Now().Unix()))

	data, err := os.ReadFile(vm.userSettingsPath)
	if err != nil {
		return fmt.Errorf("failed to read settings for backup: %w", err)
	}

	return os.WriteFile(backupFile, data, 0644)
}

// ListBackups returns a list of available backup files
func (vm *VSCodeManager) ListBackups() ([]string, error) {
	if _, err := os.Stat(vm.backupPath); os.IsNotExist(err) {
		return []string{}, nil
	}

	entries, err := os.ReadDir(vm.backupPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read backup directory: %w", err)
	}

	var backups []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasPrefix(entry.Name(), "settings_") && strings.HasSuffix(entry.Name(), ".json") {
			backups = append(backups, entry.Name())
		}
	}

	return backups, nil
}

// RestoreBackup restores VSCode settings from a backup file
func (vm *VSCodeManager) RestoreBackup(backupName string) error {
	backupFile := filepath.Join(vm.backupPath, backupName)

	if _, err := os.Stat(backupFile); os.IsNotExist(err) {
		return fmt.Errorf("backup file %s not found", backupName)
	}

	data, err := os.ReadFile(backupFile)
	if err != nil {
		return fmt.Errorf("failed to read backup file: %w", err)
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
