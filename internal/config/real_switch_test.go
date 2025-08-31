package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewRealSwitchManager(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "real-switch-test")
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

	// Create real switch manager
	realSwitchManager, err := NewRealSwitchManager(manager)
	if err != nil {
		t.Fatalf("NewRealSwitchManager() failed: %v", err)
	}

	if realSwitchManager == nil {
		t.Error("NewRealSwitchManager() returned nil")
	}

	// Verify paths are set correctly
	if realSwitchManager.codexDir == "" {
		t.Error("codexDir not set")
	}

	if realSwitchManager.vsCodeDir == "" {
		t.Error("vsCodeDir not set")
	}

	if realSwitchManager.configBackupDir == "" {
		t.Error("configBackupDir not set")
	}

	// Verify backup directory was created
	if _, err := os.Stat(realSwitchManager.configBackupDir); os.IsNotExist(err) {
		t.Error("Config backup directory was not created")
	}
}

func TestConvertToExtendedConfig(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "real-switch-test")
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

	rsm, err := NewRealSwitchManager(manager)
	if err != nil {
		t.Fatalf("NewRealSwitchManager() failed: %v", err)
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
	extendedConfig, err := rsm.convertToExtendedConfig(profile)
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
	tempDir, err := os.MkdirTemp("", "real-switch-test")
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

	rsm, err := NewRealSwitchManager(manager)
	if err != nil {
		t.Fatalf("NewRealSwitchManager() failed: %v", err)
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
	err = rsm.applyCodexConfig(extendedConfig)
	if err != nil {
		t.Fatalf("applyCodexConfig() failed: %v", err)
	}

	// Verify auth.json was created correctly
	authPath := filepath.Join(rsm.codexDir, "auth.json")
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
	configPath := filepath.Join(rsm.codexDir, "config.toml")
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

func TestBackupCurrentConfigs(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "real-switch-test")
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

	rsm, err := NewRealSwitchManager(manager)
	if err != nil {
		t.Fatalf("NewRealSwitchManager() failed: %v", err)
	}

	// Create some test files to backup
	err = os.MkdirAll(rsm.codexDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create codex dir: %v", err)
	}

	testAuthData := map[string]string{"OPENAI_API_KEY": "existing-key"}
	authBytes, _ := json.Marshal(testAuthData)
	err = os.WriteFile(filepath.Join(rsm.codexDir, "auth.json"), authBytes, 0644)
	if err != nil {
		t.Fatalf("Failed to create test auth.json: %v", err)
	}

	testConfigData := `model_provider = "existing"`
	err = os.WriteFile(filepath.Join(rsm.codexDir, "config.toml"), []byte(testConfigData), 0644)
	if err != nil {
		t.Fatalf("Failed to create test config.toml: %v", err)
	}

	// Test backup
	err = rsm.backupCurrentConfigs()
	if err != nil {
		t.Fatalf("backupCurrentConfigs() failed: %v", err)
	}

	// Verify backup was created
	entries, err := os.ReadDir(rsm.configBackupDir)
	if err != nil {
		t.Fatalf("Failed to read backup directory: %v", err)
	}

	if len(entries) == 0 {
		t.Error("No backup directory created")
		return
	}

	// Check first backup directory
	backupDir := filepath.Join(rsm.configBackupDir, entries[0].Name())

	// Verify auth.json backup
	authBackupPath := filepath.Join(backupDir, "codex_auth.json")
	if _, err := os.Stat(authBackupPath); os.IsNotExist(err) {
		t.Error("auth.json backup was not created")
	}

	// Verify config.toml backup
	configBackupPath := filepath.Join(backupDir, "codex_config.toml")
	if _, err := os.Stat(configBackupPath); os.IsNotExist(err) {
		t.Error("config.toml backup was not created")
	}
}

func TestGetBackupList(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "real-switch-test")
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

	rsm, err := NewRealSwitchManager(manager)
	if err != nil {
		t.Fatalf("NewRealSwitchManager() failed: %v", err)
	}

	// Test with no backups
	backups, err := rsm.GetBackupList()
	if err != nil {
		t.Fatalf("GetBackupList() failed: %v", err)
	}

	if len(backups) != 0 {
		t.Errorf("Expected 0 backups, got %d", len(backups))
	}

	// Create test backup directories
	backup1 := filepath.Join(rsm.configBackupDir, "1234567890")
	backup2 := filepath.Join(rsm.configBackupDir, "1234567891")

	err = os.MkdirAll(backup1, 0755)
	if err != nil {
		t.Fatalf("Failed to create backup1: %v", err)
	}

	err = os.MkdirAll(backup2, 0755)
	if err != nil {
		t.Fatalf("Failed to create backup2: %v", err)
	}

	// Test with backups
	backups, err = rsm.GetBackupList()
	if err != nil {
		t.Fatalf("GetBackupList() failed: %v", err)
	}

	if len(backups) != 2 {
		t.Errorf("Expected 2 backups, got %d", len(backups))
	}

	// Verify backup names
	found1, found2 := false, false
	for _, backup := range backups {
		if backup == "1234567890" {
			found1 = true
		}
		if backup == "1234567891" {
			found2 = true
		}
	}

	if !found1 || !found2 {
		t.Errorf("Expected to find both backup directories, got %v", backups)
	}
}

func TestCopyFile(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "real-switch-test")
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

	rsm, err := NewRealSwitchManager(manager)
	if err != nil {
		t.Fatalf("NewRealSwitchManager() failed: %v", err)
	}

	// Create test source file
	srcFile := filepath.Join(tempDir, "source.txt")
	testContent := "test file content"
	err = os.WriteFile(srcFile, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create source file: %v", err)
	}

	// Test copying file
	dstFile := filepath.Join(tempDir, "destination.txt")
	err = rsm.copyFile(srcFile, dstFile)
	if err != nil {
		t.Fatalf("copyFile() failed: %v", err)
	}

	// Verify destination file exists and has correct content
	if _, err := os.Stat(dstFile); os.IsNotExist(err) {
		t.Error("Destination file was not created")
	}

	content, err := os.ReadFile(dstFile)
	if err != nil {
		t.Fatalf("Failed to read destination file: %v", err)
	}

	if string(content) != testContent {
		t.Errorf("Expected content %s, got %s", testContent, string(content))
	}
}
