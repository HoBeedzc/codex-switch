package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNewVSCodeManager(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "vscode-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	manager, err := NewVSCodeManager()
	if err != nil {
		t.Fatalf("NewVSCodeManager() failed: %v", err)
	}

	if manager == nil {
		t.Error("NewVSCodeManager() returned nil")
	}

	// Verify settings path is platform appropriate
	expectedPath := getExpectedVSCodePath(tempDir)
	if manager.userSettingsPath != expectedPath {
		t.Errorf("Expected settings path %s, got %s", expectedPath, manager.userSettingsPath)
	}

	// Verify backup directory exists
	if _, err := os.Stat(filepath.Dir(manager.backupPath)); os.IsNotExist(err) {
		t.Error("Backup directory was not created")
	}
}

func getExpectedVSCodePath(homeDir string) string {
	var settingsPath string
	switch runtime.GOOS {
	case "darwin": // macOS
		settingsPath = filepath.Join(homeDir, "Library", "Application Support", "Code", "User", "settings.json")
	case "linux":
		settingsPath = filepath.Join(homeDir, ".config", "Code", "User", "settings.json")
	case "windows":
		settingsPath = filepath.Join(homeDir, "AppData", "Roaming", "Code", "User", "settings.json")
	}
	return settingsPath
}

func TestVSCodeManager_ApplySettings(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "vscode-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	manager, err := NewVSCodeManager()
	if err != nil {
		t.Fatalf("NewVSCodeManager() failed: %v", err)
	}

	// Test applying settings
	testConfig := &VSCodeConfig{
		APIBase: "https://api.test.com/v1",
		Config: map[string]interface{}{
			"model":       "gpt-4",
			"temperature": 0.7,
			"max_tokens":  2048,
		},
	}

	err = manager.ApplySettings(testConfig)
	if err != nil {
		t.Fatalf("ApplySettings() failed: %v", err)
	}

	// Verify settings were written correctly
	data, err := os.ReadFile(manager.userSettingsPath)
	if err != nil {
		t.Fatalf("Failed to read settings file: %v", err)
	}

	var settings map[string]interface{}
	err = json.Unmarshal(data, &settings)
	if err != nil {
		t.Fatalf("Failed to parse settings JSON: %v", err)
	}

	// Check applied settings
	if apiBase, ok := settings["chatgpt.apiBase"]; !ok || apiBase != testConfig.APIBase {
		t.Errorf("Expected apiBase %s, got %v", testConfig.APIBase, apiBase)
	}

	if config, ok := settings["chatgpt.config"]; !ok {
		t.Error("chatgpt.config not found in settings")
	} else {
		configMap, ok := config.(map[string]interface{})
		if !ok {
			t.Error("chatgpt.config is not a map")
		} else {
			if model, ok := configMap["model"]; !ok || model != "gpt-4" {
				t.Errorf("Expected model gpt-4, got %v", model)
			}
		}
	}

	// Check metadata
	if managedKeys, ok := settings["codex-switch.managedKeys"]; !ok {
		t.Error("codex-switch.managedKeys not found")
	} else {
		keys, ok := managedKeys.([]interface{})
		if !ok {
			t.Error("codex-switch.managedKeys is not an array")
		} else if len(keys) != 2 {
			t.Errorf("Expected 2 managed keys, got %d", len(keys))
		}
	}
}

func TestVSCodeManager_GetManagedSettings(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "vscode-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	manager, err := NewVSCodeManager()
	if err != nil {
		t.Fatalf("NewVSCodeManager() failed: %v", err)
	}

	// Create test settings file
	testSettings := map[string]interface{}{
		"chatgpt.apiBase": "https://api.test.com/v1",
		"chatgpt.config": map[string]interface{}{
			"model":       "gpt-4",
			"temperature": 0.7,
		},
		"codex-switch.managedKeys": []string{"chatgpt.apiBase", "chatgpt.config"},
		"codex-switch.version":     "1.0.0",
		"other.setting":            "should not be included",
	}

	data, err := json.MarshalIndent(testSettings, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test settings: %v", err)
	}

	err = os.WriteFile(manager.userSettingsPath, data, 0644)
	if err != nil {
		t.Fatalf("Failed to write test settings: %v", err)
	}

	// Get managed settings
	config, err := manager.GetManagedSettings()
	if err != nil {
		t.Fatalf("GetManagedSettings() failed: %v", err)
	}

	// Verify returned config
	if config.APIBase != "https://api.test.com/v1" {
		t.Errorf("Expected APIBase https://api.test.com/v1, got %s", config.APIBase)
	}

	if config.Config == nil {
		t.Error("Config is nil")
	} else {
		if model, ok := config.Config["model"]; !ok || model != "gpt-4" {
			t.Errorf("Expected model gpt-4, got %v", model)
		}
		if temp, ok := config.Config["temperature"]; !ok || temp != 0.7 {
			t.Errorf("Expected temperature 0.7, got %v", temp)
		}
	}
}

func TestVSCodeManager_RestoreSettings(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "vscode-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	manager, err := NewVSCodeManager()
	if err != nil {
		t.Fatalf("NewVSCodeManager() failed: %v", err)
	}

	// Create test settings with managed keys
	testSettings := map[string]interface{}{
		"chatgpt.apiBase": "https://api.test.com/v1",
		"chatgpt.config": map[string]interface{}{
			"model": "gpt-4",
		},
		"codex-switch.managedKeys": []interface{}{"chatgpt.apiBase", "chatgpt.config"},
		"codex-switch.version":     "1.0.0",
		"other.setting":            "should remain",
	}

	data, err := json.MarshalIndent(testSettings, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test settings: %v", err)
	}

	err = os.WriteFile(manager.userSettingsPath, data, 0644)
	if err != nil {
		t.Fatalf("Failed to write test settings: %v", err)
	}

	// Restore settings
	err = manager.RestoreSettings()
	if err != nil {
		t.Fatalf("RestoreSettings() failed: %v", err)
	}

	// Verify managed keys were removed
	data, err = os.ReadFile(manager.userSettingsPath)
	if err != nil {
		t.Fatalf("Failed to read settings file: %v", err)
	}

	var settings map[string]interface{}
	err = json.Unmarshal(data, &settings)
	if err != nil {
		t.Fatalf("Failed to parse settings JSON: %v", err)
	}

	// Managed keys should be removed
	if _, exists := settings["chatgpt.apiBase"]; exists {
		t.Error("chatgpt.apiBase should have been removed")
	}
	if _, exists := settings["chatgpt.config"]; exists {
		t.Error("chatgpt.config should have been removed")
	}
	if _, exists := settings["codex-switch.managedKeys"]; exists {
		t.Error("codex-switch.managedKeys should have been removed")
	}
	if _, exists := settings["codex-switch.version"]; exists {
		t.Error("codex-switch.version should have been removed")
	}

	// Non-managed keys should remain
	if other, exists := settings["other.setting"]; !exists || other != "should remain" {
		t.Error("other.setting should have been preserved")
	}
}

func TestVSCodeManager_IsVSCodeConfigured(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "vscode-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	manager, err := NewVSCodeManager()
	if err != nil {
		t.Fatalf("NewVSCodeManager() failed: %v", err)
	}

	// Should return false when no settings file exists
	if manager.IsVSCodeConfigured() {
		t.Error("Expected false when no settings file exists")
	}

	// Create settings without managed keys
	testSettings := map[string]interface{}{
		"other.setting": "value",
	}

	data, err := json.MarshalIndent(testSettings, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test settings: %v", err)
	}

	err = os.WriteFile(manager.userSettingsPath, data, 0644)
	if err != nil {
		t.Fatalf("Failed to write test settings: %v", err)
	}

	// Should return false when no managed keys exist
	if manager.IsVSCodeConfigured() {
		t.Error("Expected false when no managed keys exist")
	}

	// Add managed keys
	testSettings["codex-switch.managedKeys"] = []string{"test"}
	data, err = json.MarshalIndent(testSettings, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test settings: %v", err)
	}

	err = os.WriteFile(manager.userSettingsPath, data, 0644)
	if err != nil {
		t.Fatalf("Failed to write test settings: %v", err)
	}

	// Should return true when managed keys exist
	if !manager.IsVSCodeConfigured() {
		t.Error("Expected true when managed keys exist")
	}
}

func TestVSCodeManager_ValidateVSCodeInstallation(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "vscode-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	manager, err := NewVSCodeManager()
	if err != nil {
		t.Fatalf("NewVSCodeManager() failed: %v", err)
	}

	// Should succeed since NewVSCodeManager creates the directory
	err = manager.ValidateVSCodeInstallation()
	if err != nil {
		t.Errorf("ValidateVSCodeInstallation() failed: %v", err)
	}

	// Test with non-existent directory
	invalidManager := &VSCodeManager{
		userSettingsPath: filepath.Join(tempDir, "nonexistent", "settings.json"),
	}

	err = invalidManager.ValidateVSCodeInstallation()
	if err == nil {
		t.Error("Expected ValidateVSCodeInstallation() to fail with non-existent directory")
	}
}

func TestGetSettingsPreview(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "vscode-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	manager, err := NewVSCodeManager()
	if err != nil {
		t.Fatalf("NewVSCodeManager() failed: %v", err)
	}

	testConfig := &VSCodeConfig{
		APIBase: "https://api.test.com/v1",
		Config: map[string]interface{}{
			"model":       "gpt-4",
			"temperature": 0.7,
		},
	}

	preview, err := manager.GetSettingsPreview(testConfig)
	if err != nil {
		t.Fatalf("GetSettingsPreview() failed: %v", err)
	}

	if preview == "" {
		t.Error("Expected non-empty preview")
	}

	// Verify preview contains expected content
	var previewData map[string]interface{}
	err = json.Unmarshal([]byte(preview), &previewData)
	if err != nil {
		t.Fatalf("Preview is not valid JSON: %v", err)
	}

	if apiBase, ok := previewData["chatgpt.apiBase"]; !ok || apiBase != testConfig.APIBase {
		t.Errorf("Preview missing or incorrect apiBase: %v", apiBase)
	}

	if _, ok := previewData["chatgpt.config"]; !ok {
		t.Error("Preview missing chatgpt.config")
	}
}
