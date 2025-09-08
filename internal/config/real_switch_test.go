package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewConfigurationApplier(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "config-applier-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create a test manager
	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	err = manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	// Create configuration applier
	configApplier, err := NewConfigurationApplier(manager)
	if err != nil {
		t.Fatalf("NewConfigurationApplier() failed: %v", err)
	}

	if configApplier == nil {
		t.Error("NewConfigurationApplier() returned nil")
		return // Early return to prevent nil pointer dereference
	}

	// Verify paths are set correctly
	if configApplier.codexDir == "" {
		t.Error("codexDir not set")
	}

	if configApplier.vsCodeDir == "" {
		t.Error("vsCodeDir not set")
	}

	// Note: configBackupDir field was removed from ConfigurationApplier
	// Backup functionality is handled by the Manager instead
}

func TestConvertToExtendedConfig(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "config-applier-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create a test manager
	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	err = manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	ca, err := NewConfigurationApplier(manager)
	if err != nil {
		t.Fatalf("NewConfigurationApplier() failed: %v", err)
	}

	// Create test profile with codex and vscode config
	profile := &Profile{
		Name:        "test-profile",
		Description: "Test Profile",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Config: Config{
			APIKey:  "test-api-key",
			BaseURL: "https://api.test.com/v1",
			Model:   "gpt-4",
			WorkspaceSettings: map[string]interface{}{
				"codex_config": map[string]interface{}{
					"model_provider":         "openai",
					"model":                  "gpt-4",
					"model_reasoning_effort": "medium",
					"wire_api":               "openai_compatible",
					"env_key":                "OPENAI_API_KEY",
					"base_url":               "https://api.test.com/v1",
				},
			},
			PluginConfiguration: map[string]interface{}{
				"vscode_config": map[string]interface{}{
					"chatgpt.apiBase": "https://api.test.com/v1",
					"chatgpt.config": map[string]interface{}{
						"model":       "gpt-4",
						"temperature": 0.7,
					},
				},
			},
		},
	}

	// Test conversion
	extendedConfig, err := ca.convertToExtendedConfig(profile)
	if err != nil {
		t.Fatalf("convertToExtendedConfig() failed: %v", err)
	}

	// Verify base config
	if extendedConfig.Config.APIKey != profile.Config.APIKey {
		t.Errorf("Expected APIKey %s, got %s", profile.Config.APIKey, extendedConfig.Config.APIKey)
	}

	// Verify codex config
	if extendedConfig.CodexConfig == nil {
		t.Error("CodexConfig is nil")
	} else {
		if extendedConfig.CodexConfig.ModelProvider != "openai" {
			t.Errorf("Expected ModelProvider openai, got %s", extendedConfig.CodexConfig.ModelProvider)
		}
		if extendedConfig.CodexConfig.Model != "gpt-4" {
			t.Errorf("Expected Model gpt-4, got %s", extendedConfig.CodexConfig.Model)
		}
	}

	// Verify vscode config
	if extendedConfig.VSCodeConfig == nil {
		t.Error("VSCodeConfig is nil")
	} else {
		if extendedConfig.VSCodeConfig.APIBase != "https://api.test.com/v1" {
			t.Errorf("Expected APIBase https://api.test.com/v1, got %s", extendedConfig.VSCodeConfig.APIBase)
		}
		if extendedConfig.VSCodeConfig.Config == nil {
			t.Error("VSCode Config is nil")
		}
	}
}

func TestApplyCodexConfig(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "config-applier-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create a test manager
	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	err = manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	ca, err := NewConfigurationApplier(manager)
	if err != nil {
		t.Fatalf("NewConfigurationApplier() failed: %v", err)
	}

	// Create test extended config
	extendedConfig := &ExtendedConfig{
		Config: Config{
			APIKey:  "test-api-key",
			BaseURL: "https://api.test.com/v1",
		},
		CodexConfig: &CodexConfig{
			ModelProvider:        "openai",
			Model:                "gpt-4",
			ModelReasoningEffort: "medium",
			WireAPI:              "openai_compatible",
			EnvKey:               "OPENAI_API_KEY",
			BaseURL:              "https://api.test.com/v1",
		},
	}

	// Test applying codex config
	err = ca.applyCodexConfig(extendedConfig)
	if err != nil {
		t.Fatalf("applyCodexConfig() failed: %v", err)
	}

	// Verify auth.json was created correctly
	authPath := filepath.Join(ca.codexDir, "auth.json")
	if _, err := os.Stat(authPath); os.IsNotExist(err) {
		t.Error("auth.json was not created")
	} else {
		data, err := os.ReadFile(authPath)
		if err != nil {
			t.Fatalf("Failed to read auth.json: %v", err)
		}

		var authData CodexAuthJSON
		err = json.Unmarshal(data, &authData)
		if err != nil {
			t.Fatalf("Failed to parse auth.json: %v", err)
		}

		if authData.OpenAIAPIKey != "test-api-key" {
			t.Errorf("Expected OpenAIAPIKey test-api-key, got %s", authData.OpenAIAPIKey)
		}
	}

	// Verify config.toml was created correctly
	configPath := filepath.Join(ca.codexDir, "config.toml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("config.toml was not created")
	} else {
		data, err := os.ReadFile(configPath)
		if err != nil {
			t.Fatalf("Failed to read config.toml: %v", err)
		}

		content := string(data)

		// Check key values in TOML content
		if !strings.Contains(content, `model_provider = "openai"`) {
			t.Error("config.toml missing model_provider")
		}
		if !strings.Contains(content, `model = "gpt-4"`) {
			t.Error("config.toml missing model")
		}
		if !strings.Contains(content, `model_reasoning_effort = "medium"`) {
			t.Error("config.toml missing model_reasoning_effort")
		}
	}
}

func TestConfigurationApplier_ApplyProfile(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "config-applier-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create a test manager
	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	err = manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	ca, err := NewConfigurationApplier(manager)
	if err != nil {
		t.Fatalf("NewConfigurationApplier() failed: %v", err)
	}

	// Create and save a test profile
	testProfile := &Profile{
		Name:        "test-profile",
		Description: "Test Profile",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Config: Config{
			APIKey:  "test-api-key",
			BaseURL: "https://api.test.com/v1",
			Model:   "gpt-4",
		},
	}

	err = manager.SaveProfile(testProfile)
	if err != nil {
		t.Fatalf("Failed to save test profile: %v", err)
	}

	// Test applying profile
	err = ca.ApplyProfile(testProfile.Name)
	if err != nil {
		t.Fatalf("Failed to apply profile: %v", err)
	}

	// Verify that configuration files were created
	authPath := filepath.Join(ca.codexDir, "auth.json")
	if _, err := os.Stat(authPath); os.IsNotExist(err) {
		t.Error("auth.json was not created")
	}

	configPath := filepath.Join(ca.codexDir, "config.toml")
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("config.toml was not created")
	}
}

// Backup functionality tests removed - backup methods moved to Manager
