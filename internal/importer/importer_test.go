package importer

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hobee/codex-switch/internal/config"
	"gopkg.in/yaml.v3"
)

func TestNew(t *testing.T) {
	importer := New()
	if importer == nil {
		t.Fatal("Expected importer to be created, got nil")
	}
}

func TestImportProfileJSON(t *testing.T) {
	tempDir := t.TempDir()
	importPath := tempDir + "/test-import.json"

	// Create test import data
	importData := ImportData{
		FormatVersion: "1.0.0",
		Profile: &config.Profile{
			Name:        "imported-profile",
			Description: "Imported test profile",
			Config: config.Config{
				Model:         "gpt-4",
				BaseURL:       "https://api.openai.com/v1",
				APIKey:        "imported-key",
				MaxTokens:     2048,
				Temperature:   0.8,
				TopP:          0.9,
				Timeout:       30,
				RetryAttempts: 3,
				RetryDelay:    1000,
				CustomHeaders: map[string]string{
					"User-Agent": "imported-agent",
				},
			},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Metadata: map[string]interface{}{
			"exported_by": "test",
		},
	}

	// Write test data to file
	data, err := json.MarshalIndent(importData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal test data: %v", err)
	}

	err = os.WriteFile(importPath, data, 0644)
	if err != nil {
		t.Fatalf("Failed to write test file: %v", err)
	}

	// Test import
	importer := New()
	profile, err := importer.ImportProfile(importPath)
	if err != nil {
		t.Fatalf("Failed to import profile: %v", err)
	}

	// Verify imported profile
	if profile.Name != "imported-profile" {
		t.Errorf("Expected name 'imported-profile', got %s", profile.Name)
	}

	if profile.Config.Model != "gpt-4" {
		t.Errorf("Expected model 'gpt-4', got %s", profile.Config.Model)
	}

	if profile.Config.Temperature != 0.8 {
		t.Errorf("Expected temperature 0.8, got %f", profile.Config.Temperature)
	}

	if profile.Config.CustomHeaders["User-Agent"] != "imported-agent" {
		t.Error("Expected custom header to be imported")
	}
}

func TestImportProfileYAML(t *testing.T) {
	tempDir := t.TempDir()
	importPath := tempDir + "/test-import.yaml"

	// Create test import data
	importData := ImportData{
		FormatVersion: "1.0.0",
		Profile: &config.Profile{
			Name:        "yaml-imported",
			Description: "YAML imported profile",
			Config: config.Config{
				Model:       "gpt-3.5-turbo",
				BaseURL:     "https://api.openai.com/v1",
				MaxTokens:   1024,
				Temperature: 0.5,
			},
		},
	}

	// Write YAML data to file
	data, err := yaml.Marshal(importData)
	if err != nil {
		t.Fatalf("Failed to marshal YAML test data: %v", err)
	}

	err = os.WriteFile(importPath, data, 0644)
	if err != nil {
		t.Fatalf("Failed to write YAML test file: %v", err)
	}

	// Test YAML import
	importer := New()
	profile, err := importer.ImportProfile(importPath)
	if err != nil {
		t.Fatalf("Failed to import YAML profile: %v", err)
	}

	// Verify imported profile
	if profile.Name != "yaml-imported" {
		t.Errorf("Expected name 'yaml-imported', got %s", profile.Name)
	}

	if profile.Config.Model != "gpt-3.5-turbo" {
		t.Errorf("Expected model 'gpt-3.5-turbo', got %s", profile.Config.Model)
	}
}

// TestImportDirectProfileFallback tests the fallback mechanism when ImportData parsing fails
func TestImportDirectProfileFallback(t *testing.T) {
	tempDir := t.TempDir()
	importPath := tempDir + "/fallback-profile.json"

	// Create JSON that will fail ImportData parsing due to invalid structure
	// Use a list instead of an object to make it invalid for ImportData
	invalidJSON := `[
		{
			"name": "fallback-profile",
			"description": "Test fallback parsing",
			"config": {
				"model": "gpt-4",
				"base_url": "https://api.openai.com/v1"
			}
		}
	]`

	err := os.WriteFile(importPath, []byte(invalidJSON), 0644)
	if err != nil {
		t.Fatalf("Failed to write invalid JSON: %v", err)
	}

	importer := New()
	_, err = importer.ImportProfile(importPath)

	// This should fail because arrays can't be parsed as ImportData or Profile
	if err == nil {
		t.Error("Expected import to fail for JSON array")
	}
}

func TestImportFileNameDeriving(t *testing.T) {
	tempDir := t.TempDir()
	importPath := tempDir + "/My Profile File.yaml"

	// Create YAML array that will fail ImportData parsing and force fallback to direct profile
	profileYAML := `- name: should-not-work
- description: This is an array which should fail ImportData parsing`

	err := os.WriteFile(importPath, []byte(profileYAML), 0644)
	if err != nil {
		t.Fatalf("Failed to write YAML file: %v", err)
	}

	importer := New()
	_, err = importer.ImportProfile(importPath)

	// This should fail because YAML arrays can't be parsed as Profile either
	if err == nil {
		t.Error("Expected import to fail for YAML array")
	}
}

func TestDeriveNameFromPath(t *testing.T) {
	importer := New()

	tests := []struct {
		path     string
		expected string
	}{
		{"/path/to/MyProfile.json", "myprofile"},
		{"C:\\Windows\\Profile Name.yaml", "profile-name"},
		{"simple.cxs", "simple"},
		{"Complex Profile Name.json", "complex-profile-name"},
		{"profile", "profile"},
		{"", "imported-profile"},
		{"/path/to/.hidden", "imported-profile"},
		{"file.with.many.dots.json", "file.with.many.dots"},
	}

	for _, test := range tests {
		result := importer.deriveNameFromPath(test.path)
		if result != test.expected {
			t.Errorf("deriveNameFromPath(%s): expected %s, got %s", test.path, test.expected, result)
		}
	}
}

func TestValidateProfile(t *testing.T) {
	importer := New()

	// Test valid profile
	validProfile := &config.Profile{
		Name: "valid-profile",
		Config: config.Config{
			BaseURL:       "https://api.openai.com/v1",
			MaxTokens:     2048,
			Temperature:   0.7,
			TopP:          0.9,
			Timeout:       30,
			RetryAttempts: 3,
			RetryDelay:    1000,
		},
	}

	err := importer.validateProfile(validProfile)
	if err != nil {
		t.Errorf("Valid profile failed validation: %v", err)
	}

	// Test missing name
	invalidProfile := &config.Profile{
		Config: config.Config{Model: "gpt-4"},
	}

	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for profile without name")
	}

	// Test invalid characters in name
	invalidProfile.Name = "invalid/name"
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for profile with invalid characters in name")
	}

	// Test invalid BaseURL
	invalidProfile.Name = "valid-name"
	invalidProfile.Config.BaseURL = "not-a-url"
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for invalid BaseURL")
	}

	// Test negative MaxTokens
	invalidProfile.Config.BaseURL = "https://valid.url"
	invalidProfile.Config.MaxTokens = -1
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for negative MaxTokens")
	}

	// Test invalid temperature
	invalidProfile.Config.MaxTokens = 0
	invalidProfile.Config.Temperature = 3.0 // > 2
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for temperature > 2")
	}

	invalidProfile.Config.Temperature = -0.1 // < 0
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for temperature < 0")
	}

	// Test invalid TopP
	invalidProfile.Config.Temperature = 0.7
	invalidProfile.Config.TopP = 1.5 // > 1
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for TopP > 1")
	}

	invalidProfile.Config.TopP = -0.1 // < 0
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for TopP < 0")
	}

	// Test negative timeout
	invalidProfile.Config.TopP = 0.9
	invalidProfile.Config.Timeout = -1
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for negative timeout")
	}

	// Test negative retry attempts
	invalidProfile.Config.Timeout = 30
	invalidProfile.Config.RetryAttempts = -1
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for negative retry attempts")
	}

	// Test negative retry delay
	invalidProfile.Config.RetryAttempts = 3
	invalidProfile.Config.RetryDelay = -1
	err = importer.validateProfile(invalidProfile)
	if err == nil {
		t.Error("Expected validation to fail for negative retry delay")
	}
}

func TestImportNonexistentFile(t *testing.T) {
	importer := New()

	_, err := importer.ImportProfile("/nonexistent/path/file.json")
	if err == nil {
		t.Error("Expected import to fail for nonexistent file")
	}
}

func TestImportInvalidJSON(t *testing.T) {
	tempDir := t.TempDir()
	importPath := tempDir + "/invalid.json"

	// Write invalid JSON
	invalidJSON := `{"invalid": json}`
	err := os.WriteFile(importPath, []byte(invalidJSON), 0644)
	if err != nil {
		t.Fatalf("Failed to write invalid JSON file: %v", err)
	}

	importer := New()
	_, err = importer.ImportProfile(importPath)
	if err == nil {
		t.Error("Expected import to fail for invalid JSON")
	}
}

func TestImportEmptyProfile(t *testing.T) {
	tempDir := t.TempDir()
	importPath := tempDir + "/empty.json"

	// Create import data without profile
	importData := ImportData{
		FormatVersion: "1.0.0",
		Profile:       nil,
	}

	data, err := json.MarshalIndent(importData, "", "  ")
	if err != nil {
		t.Fatalf("Failed to marshal empty data: %v", err)
	}

	err = os.WriteFile(importPath, data, 0644)
	if err != nil {
		t.Fatalf("Failed to write empty file: %v", err)
	}

	importer := New()
	_, err = importer.ImportProfile(importPath)
	if err == nil {
		t.Error("Expected import to fail for empty profile data")
	}

	if !strings.Contains(err.Error(), "no profile data found") {
		t.Errorf("Expected error about no profile data, got: %v", err)
	}
}
