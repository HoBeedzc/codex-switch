package importer

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/hobee/codex-switch/internal/config"
	"gopkg.in/yaml.v3"
)

type ImportData struct {
	FormatVersion string                 `json:"format_version" yaml:"format_version"`
	Profile       *config.Profile        `json:"profile" yaml:"profile"`
	Metadata      map[string]interface{} `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

type Importer struct{}

func New() *Importer {
	return &Importer{}
}

func (i *Importer) ImportProfile(filePath string) (*config.Profile, error) {
	// Read file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read import file: %w", err)
	}

	// Try to detect format and parse
	var importData ImportData

	// First try JSON (for .cxs files)
	if err := json.Unmarshal(data, &importData); err != nil {
		// If JSON fails, try YAML
		if yamlErr := yaml.Unmarshal(data, &importData); yamlErr != nil {
			// If both fail, try to parse as direct profile (legacy support)
			return i.importDirectProfile(data, filePath)
		}
	}

	// Validate import data
	if importData.Profile == nil {
		return nil, fmt.Errorf("no profile data found in import file")
	}

	// Validate profile
	if err := i.validateProfile(importData.Profile); err != nil {
		return nil, fmt.Errorf("invalid profile data: %w", err)
	}

	return importData.Profile, nil
}

func (i *Importer) importDirectProfile(data []byte, filePath string) (*config.Profile, error) {
	var profile config.Profile

	// Try YAML first
	if err := yaml.Unmarshal(data, &profile); err != nil {
		// If YAML fails, try JSON
		if jsonErr := json.Unmarshal(data, &profile); jsonErr != nil {
			return nil, fmt.Errorf("failed to parse file as profile: YAML error: %v, JSON error: %v", err, jsonErr)
		}
	}

	// If no name is set, derive from filename
	if profile.Name == "" {
		profile.Name = i.deriveNameFromPath(filePath)
	}

	// Validate profile
	if err := i.validateProfile(&profile); err != nil {
		return nil, fmt.Errorf("invalid profile data: %w", err)
	}

	return &profile, nil
}

func (i *Importer) validateProfile(profile *config.Profile) error {
	if profile.Name == "" {
		return fmt.Errorf("profile name is required")
	}

	// Basic validation - ensure name doesn't contain invalid characters
	if strings.ContainsAny(profile.Name, "/\\:*?\"<>|") {
		return fmt.Errorf("profile name contains invalid characters")
	}

	// Validate configuration if present
	if profile.Config.BaseURL != "" {
		if !strings.HasPrefix(profile.Config.BaseURL, "http://") && 
		   !strings.HasPrefix(profile.Config.BaseURL, "https://") {
			return fmt.Errorf("base URL must start with http:// or https://")
		}
	}

	if profile.Config.MaxTokens < 0 {
		return fmt.Errorf("max tokens cannot be negative")
	}

	if profile.Config.Temperature < 0 || profile.Config.Temperature > 2 {
		return fmt.Errorf("temperature must be between 0 and 2")
	}

	if profile.Config.TopP < 0 || profile.Config.TopP > 1 {
		return fmt.Errorf("top_p must be between 0 and 1")
	}

	if profile.Config.Timeout < 0 {
		return fmt.Errorf("timeout cannot be negative")
	}

	if profile.Config.RetryAttempts < 0 {
		return fmt.Errorf("retry attempts cannot be negative")
	}

	if profile.Config.RetryDelay < 0 {
		return fmt.Errorf("retry delay cannot be negative")
	}

	return nil
}

func (i *Importer) deriveNameFromPath(filePath string) string {
	// Extract filename without extension
	filename := filePath
	
	// Remove directory path
	if lastSlash := strings.LastIndex(filename, "/"); lastSlash != -1 {
		filename = filename[lastSlash+1:]
	}
	if lastBackslash := strings.LastIndex(filename, "\\"); lastBackslash != -1 {
		filename = filename[lastBackslash+1:]
	}
	
	// Remove extension
	if lastDot := strings.LastIndex(filename, "."); lastDot != -1 {
		filename = filename[:lastDot]
	}
	
	// Clean up the name
	filename = strings.ReplaceAll(filename, " ", "-")
	filename = strings.ToLower(filename)
	
	if filename == "" {
		filename = "imported-profile"
	}
	
	return filename
}