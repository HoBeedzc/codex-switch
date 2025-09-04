package config

import (
	"os"
	"testing"
	"time"
)

func TestManagerCreation(t *testing.T) {
	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	if manager == nil {
		t.Fatal("Manager is nil")
	}
}

func TestManagerInitialization(t *testing.T) {
	// Create temporary directory
	tempDir := t.TempDir()

	// Override home directory for testing
	oldHome := os.Getenv("HOME")
	defer os.Setenv("HOME", oldHome)
	os.Setenv("HOME", tempDir)

	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	err = manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	// Check if directories were created
	expectedDirs := []string{
		manager.GetConfigDir(),
		manager.GetProfilesDir(),
		manager.GetTemplatesDir(),
	}

	for _, dir := range expectedDirs {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			t.Errorf("Expected directory %s was not created", dir)
		}
	}
}

func TestProfileOperations(t *testing.T) {
	// Create temporary directory
	tempDir := t.TempDir()

	// Override home directory for testing
	oldHome := os.Getenv("HOME")
	defer os.Setenv("HOME", oldHome)
	os.Setenv("HOME", tempDir)

	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	err = manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	// Test profile creation
	profile := &Profile{
		Name:        "test-profile",
		Description: "Test profile",
		Config: Config{
			Model:       "test-model",
			BaseURL:     "https://api.test.com",
			MaxTokens:   1024,
			Temperature: 0.7,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = manager.SaveProfile(profile)
	if err != nil {
		t.Fatalf("Failed to save profile: %v", err)
	}

	// Test profile loading
	loadedProfile, err := manager.LoadProfile("test-profile")
	if err != nil {
		t.Fatalf("Failed to load profile: %v", err)
	}

	if loadedProfile.Name != profile.Name {
		t.Errorf("Expected profile name %s, got %s", profile.Name, loadedProfile.Name)
	}

	if loadedProfile.Config.Model != profile.Config.Model {
		t.Errorf("Expected model %s, got %s", profile.Config.Model, loadedProfile.Config.Model)
	}

	// Test profile listing
	profiles, err := manager.ListProfiles()
	if err != nil {
		t.Fatalf("Failed to list profiles: %v", err)
	}

	if len(profiles) != 1 {
		t.Errorf("Expected 1 profile, got %d", len(profiles))
	}

	// Test profile existence check
	if !manager.ProfileExists("test-profile") {
		t.Error("Profile should exist")
	}

	if manager.ProfileExists("non-existent") {
		t.Error("Non-existent profile should not exist")
	}

	// Test profile deletion
	err = manager.DeleteProfile("test-profile")
	if err != nil {
		t.Fatalf("Failed to delete profile: %v", err)
	}

	if manager.ProfileExists("test-profile") {
		t.Error("Profile should not exist after deletion")
	}
}

func TestCurrentProfile(t *testing.T) {
	// Create temporary directory
	tempDir := t.TempDir()

	// Override home directory for testing
	oldHome := os.Getenv("HOME")
	defer os.Setenv("HOME", oldHome)
	os.Setenv("HOME", tempDir)

	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	err = manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	// Initially no current profile
	currentName, err := manager.GetCurrentProfileName()
	if err != nil {
		t.Fatalf("Failed to get current profile name: %v", err)
	}

	if currentName != "" {
		t.Errorf("Expected empty current profile, got %s", currentName)
	}

	// Create and set current profile
	profile := &Profile{
		Name: "current-test",
		Config: Config{
			Model: "test-model",
		},
	}

	err = manager.SaveProfile(profile)
	if err != nil {
		t.Fatalf("Failed to save profile: %v", err)
	}

	err = manager.SetCurrentProfile("current-test")
	if err != nil {
		t.Fatalf("Failed to set current profile: %v", err)
	}

	// Check current profile
	currentName, err = manager.GetCurrentProfileName()
	if err != nil {
		t.Fatalf("Failed to get current profile name: %v", err)
	}

	if currentName != "current-test" {
		t.Errorf("Expected current profile 'current-test', got %s", currentName)
	}

	currentProfile, err := manager.GetCurrentProfile()
	if err != nil {
		t.Fatalf("Failed to get current profile: %v", err)
	}

	if currentProfile.Name != "current-test" {
		t.Errorf("Expected current profile name 'current-test', got %s", currentProfile.Name)
	}
}

func TestEmptyConfig(t *testing.T) {
	manager, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	config := manager.GetEmptyConfig()

	// Check that essential default values are set
	if config.BaseURL == "" {
		t.Error("Expected default BaseURL to be set")
	}

	if config.Model == "" {
		t.Error("Expected default Model to be set")
	}

	if config.LogLevel == "" {
		t.Error("Expected default LogLevel to be set")
	}

	if config.OutputFormat == "" {
		t.Error("Expected default OutputFormat to be set")
	}

	// Check that optional values are NOT set (empty config template)
	if config.MaxTokens != 0 {
		t.Error("Expected MaxTokens to be empty in template config")
	}

	if config.Temperature != 0 {
		t.Error("Expected Temperature to be empty in template config")
	}

	if config.APIKey != "" {
		t.Error("Expected APIKey to be empty in template config")
	}
}
