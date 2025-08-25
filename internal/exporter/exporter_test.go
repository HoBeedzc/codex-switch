package exporter

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/hobee/codex-switch/internal/config"
	"gopkg.in/yaml.v3"
)

func TestNew(t *testing.T) {
	exporter := New()
	if exporter == nil {
		t.Fatal("Expected exporter to be created, got nil")
	}
}

func TestExportProfileJSON(t *testing.T) {
	tempDir := t.TempDir()
	outputPath := tempDir + "/test-export.json"

	profile := &config.Profile{
		Name:        "test-profile",
		Description: "Test profile for export",
		Config: config.Config{
			Model:       "gpt-3.5-turbo",
			BaseURL:     "https://api.openai.com/v1",
			APIKey:      "test-secret-key",
			MaxTokens:   2048,
			Temperature: 0.7,
			CustomHeaders: map[string]string{
				"User-Agent":      "codex-switch",
				"X-API-Key":       "secret-header",
				"Authorization":   "Bearer token",
				"Content-Type":    "application/json",
			},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	exporter := New()

	// Test export with secrets
	err := exporter.ExportProfile(profile, outputPath, true)
	if err != nil {
		t.Fatalf("Failed to export profile with secrets: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Error("Export file was not created")
	}

	// Read and verify content
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read export file: %v", err)
	}

	var exportData ExportData
	err = json.Unmarshal(data, &exportData)
	if err != nil {
		t.Fatalf("Failed to parse export data: %v", err)
	}

	// Verify export data structure
	if exportData.FormatVersion != "1.0.0" {
		t.Errorf("Expected format version '1.0.0', got %s", exportData.FormatVersion)
	}

	if exportData.Profile.Name != profile.Name {
		t.Errorf("Expected profile name %s, got %s", profile.Name, exportData.Profile.Name)
	}

	if exportData.Profile.Config.APIKey != profile.Config.APIKey {
		t.Error("Expected API key to be preserved when including secrets")
	}

	if exportData.Metadata.IncludeSecrets != true {
		t.Error("Expected metadata to indicate secrets are included")
	}

	// Test export without secrets
	outputPathNoSecrets := tempDir + "/test-export-no-secrets.json"
	err = exporter.ExportProfile(profile, outputPathNoSecrets, false)
	if err != nil {
		t.Fatalf("Failed to export profile without secrets: %v", err)
	}

	// Read and verify content without secrets
	dataNoSecrets, err := os.ReadFile(outputPathNoSecrets)
	if err != nil {
		t.Fatalf("Failed to read export file without secrets: %v", err)
	}

	var exportDataNoSecrets ExportData
	err = json.Unmarshal(dataNoSecrets, &exportDataNoSecrets)
	if err != nil {
		t.Fatalf("Failed to parse export data without secrets: %v", err)
	}

	if exportDataNoSecrets.Profile.Config.APIKey != "" {
		t.Error("Expected API key to be removed when not including secrets")
	}

	if exportDataNoSecrets.Metadata.IncludeSecrets != false {
		t.Error("Expected metadata to indicate secrets are not included")
	}

	// Check that sensitive headers are removed
	if exportDataNoSecrets.Profile.Config.CustomHeaders["X-API-Key"] != "" {
		t.Error("Expected sensitive header X-API-Key to be removed")
	}

	if exportDataNoSecrets.Profile.Config.CustomHeaders["Authorization"] != "" {
		t.Error("Expected sensitive header Authorization to be removed")
	}

	// Check that non-sensitive headers are preserved
	if exportDataNoSecrets.Profile.Config.CustomHeaders["User-Agent"] != "codex-switch" {
		t.Error("Expected non-sensitive header User-Agent to be preserved")
	}

	if exportDataNoSecrets.Profile.Config.CustomHeaders["Content-Type"] != "application/json" {
		t.Error("Expected non-sensitive header Content-Type to be preserved")
	}
}

func TestExportProfileYAML(t *testing.T) {
	tempDir := t.TempDir()
	outputPath := tempDir + "/test-export.yaml"

	profile := &config.Profile{
		Name:        "yaml-profile",
		Description: "YAML export test",
		Config: config.Config{
			Model:       "gpt-4",
			BaseURL:     "https://api.openai.com/v1",
			MaxTokens:   4096,
			Temperature: 0.5,
		},
	}

	exporter := New()
	err := exporter.ExportProfile(profile, outputPath, true)
	if err != nil {
		t.Fatalf("Failed to export profile as YAML: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Error("YAML export file was not created")
	}

	// Read and verify YAML content
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read YAML export file: %v", err)
	}

	var exportData ExportData
	err = yaml.Unmarshal(data, &exportData)
	if err != nil {
		t.Fatalf("Failed to parse YAML export data: %v", err)
	}

	if exportData.Profile.Name != profile.Name {
		t.Errorf("Expected profile name %s, got %s", profile.Name, exportData.Profile.Name)
	}

	if exportData.Profile.Config.Model != profile.Config.Model {
		t.Errorf("Expected model %s, got %s", profile.Config.Model, exportData.Profile.Config.Model)
	}
}

func TestIsYAMLFile(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"test.yaml", true},
		{"test.yml", true},
		{"test.json", false},
		{"test.cxs", false},
		{"test.txt", false},
		{"yaml", false},
		{"", false},
		{"file.YAML", false}, // case sensitive
	}

	for _, test := range tests {
		result := isYAMLFile(test.path)
		if result != test.expected {
			t.Errorf("isYAMLFile(%s): expected %v, got %v", test.path, test.expected, result)
		}
	}
}

func TestIsSensitiveHeader(t *testing.T) {
	tests := []struct {
		header   string
		expected bool
	}{
		{"authorization", true},
		{"Authorization", true},
		{"x-api-key", true},
		{"X-API-Key", true},
		{"x-auth-token", true},
		{"bearer", true},
		{"token", true},
		{"secret", true},
		{"password", true},
		{"auth", true},
		{"user-agent", false},
		{"content-type", false},
		{"accept", false},
		{"", false},
		{"custom-header", false},
	}

	for _, test := range tests {
		result := isSensitiveHeader(test.header)
		if result != test.expected {
			t.Errorf("isSensitiveHeader(%s): expected %v, got %v", test.header, test.expected, result)
		}
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		s        string
		substr   string
		expected bool
	}{
		{"authorization", "auth", true},
		{"x-api-key", "api", true},
		{"bearer-token", "bearer", true},
		{"user-agent", "secret", false},
		{"", "", true},
		{"test", "", true},
		{"", "test", false},
		{"short", "longer", false},
	}

	for _, test := range tests {
		result := contains(test.s, test.substr)
		if result != test.expected {
			t.Errorf("contains(%s, %s): expected %v, got %v", test.s, test.substr, test.expected, result)
		}
	}
}

func TestContainsSubstring(t *testing.T) {
	tests := []struct {
		s        string
		substr   string
		expected bool
	}{
		{"hello world", "world", true},
		{"hello world", "hello", true},
		{"hello world", "lo wo", true},
		{"hello world", "xyz", false},
		{"test", "test", true},
		{"test", "testing", false},
		{"", "", true},
		{"test", "", true},
		{"", "test", false},
	}

	for _, test := range tests {
		result := containsSubstring(test.s, test.substr)
		if result != test.expected {
			t.Errorf("containsSubstring(%s, %s): expected %v, got %v", test.s, test.substr, test.expected, result)
		}
	}
}

func TestExportProfilePreservesOriginal(t *testing.T) {
	profile := &config.Profile{
		Name: "original-profile",
		Config: config.Config{
			APIKey: "original-key",
			CustomHeaders: map[string]string{
				"Authorization": "Bearer secret",
				"User-Agent":    "test-agent",
			},
		},
	}

	exporter := New()
	tempDir := t.TempDir()
	outputPath := tempDir + "/test.json"

	// Export without secrets
	err := exporter.ExportProfile(profile, outputPath, false)
	if err != nil {
		t.Fatalf("Failed to export profile: %v", err)
	}

	// Verify original profile was not modified
	if profile.Config.APIKey != "original-key" {
		t.Error("Original profile API key was modified")
	}

	if profile.Config.CustomHeaders["Authorization"] != "Bearer secret" {
		t.Error("Original profile custom headers were modified")
	}

	if profile.Config.CustomHeaders["User-Agent"] != "test-agent" {
		t.Error("Original profile custom headers were modified")
	}
}

func TestExportProfileWithoutCustomHeaders(t *testing.T) {
	profile := &config.Profile{
		Name: "no-headers-profile",
		Config: config.Config{
			Model:   "gpt-3.5-turbo",
			APIKey:  "test-key",
		},
	}

	exporter := New()
	tempDir := t.TempDir()
	outputPath := tempDir + "/test.json"

	// This should not panic or error when CustomHeaders is nil
	err := exporter.ExportProfile(profile, outputPath, false)
	if err != nil {
		t.Fatalf("Failed to export profile without custom headers: %v", err)
	}

	// Verify file was created and is valid
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read export file: %v", err)
	}

	var exportData ExportData
	err = json.Unmarshal(data, &exportData)
	if err != nil {
		t.Fatalf("Failed to parse export data: %v", err)
	}

	if exportData.Profile.Config.APIKey != "" {
		t.Error("Expected API key to be removed when not including secrets")
	}
}