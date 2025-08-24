package exporter

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/hobee/codex-switch/internal/config"
	"gopkg.in/yaml.v3"
)

type ExportData struct {
	FormatVersion string          `json:"format_version" yaml:"format_version"`
	ExportedAt    time.Time       `json:"exported_at" yaml:"exported_at"`
	Profile       *config.Profile `json:"profile" yaml:"profile"`
	Metadata      ExportMetadata  `json:"metadata" yaml:"metadata"`
}

type ExportMetadata struct {
	ExportedBy     string `json:"exported_by" yaml:"exported_by"`
	IncludeSecrets bool   `json:"include_secrets" yaml:"include_secrets"`
	ToolVersion    string `json:"tool_version" yaml:"tool_version"`
}

type Exporter struct{}

func New() *Exporter {
	return &Exporter{}
}

func (e *Exporter) ExportProfile(profile *config.Profile, outputPath string, includeSecrets bool) error {
	// Create a copy of the profile to avoid modifying the original
	exportProfile := *profile

	// Remove sensitive data if not including secrets
	if !includeSecrets {
		exportProfile.Config.APIKey = ""
		
		// Clear any custom headers that might contain sensitive data
		if exportProfile.Config.CustomHeaders != nil {
			sanitizedHeaders := make(map[string]string)
			for key, value := range exportProfile.Config.CustomHeaders {
				if !isSensitiveHeader(key) {
					sanitizedHeaders[key] = value
				}
			}
			exportProfile.Config.CustomHeaders = sanitizedHeaders
		}
	}

	// Create export data
	exportData := ExportData{
		FormatVersion: "1.0.0",
		ExportedAt:    time.Now(),
		Profile:       &exportProfile,
		Metadata: ExportMetadata{
			ExportedBy:     "codex-switch",
			IncludeSecrets: includeSecrets,
			ToolVersion:    "1.0.0",
		},
	}

	// Determine format based on file extension
	var data []byte
	var err error

	if isYAMLFile(outputPath) {
		data, err = yaml.Marshal(exportData)
	} else {
		// Default to JSON for .cxs files
		data, err = json.MarshalIndent(exportData, "", "  ")
	}

	if err != nil {
		return fmt.Errorf("failed to marshal export data: %w", err)
	}

	// Write to file
	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write export file: %w", err)
	}

	return nil
}

func isYAMLFile(path string) bool {
	return len(path) > 5 && (path[len(path)-5:] == ".yaml" || path[len(path)-4:] == ".yml")
}

func isSensitiveHeader(key string) bool {
	sensitiveHeaders := []string{
		"authorization",
		"x-api-key",
		"x-auth-token",
		"bearer",
		"token",
		"secret",
		"password",
		"auth",
	}

	keyLower := fmt.Sprintf("%s", key)
	for _, sensitive := range sensitiveHeaders {
		if contains(keyLower, sensitive) {
			return true
		}
	}

	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && 
		   (s == substr || 
		    (len(s) > len(substr) && 
		     (s[:len(substr)] == substr || 
		      s[len(s)-len(substr):] == substr ||
		      containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}