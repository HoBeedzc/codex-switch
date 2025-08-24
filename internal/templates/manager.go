package templates

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/hobee/codex-switch/internal/config"
	"gopkg.in/yaml.v3"
)

type Template struct {
	Name        string        `yaml:"name"`
	Description string        `yaml:"description"`
	Config      config.Config `yaml:"config"`
	Tags        []string      `yaml:"tags,omitempty"`
}

var builtinTemplates = map[string]Template{
	"basic": {
		Name:        "basic",
		Description: "Basic Codex configuration for general use",
		Config: config.Config{
			BaseURL:         "https://api.openai.com/v1",
			Model:           "code-davinci-002",
			MaxTokens:       1024,
			Temperature:     0.7,
			TopP:            1.0,
			Timeout:         30,
			RetryAttempts:   3,
			RetryDelay:      1,
			EnableStreaming: true,
			EnableAutoSave:  true,
			LogLevel:        "info",
			OutputFormat:    "json",
		},
		Tags: []string{"general", "basic"},
	},
	"advanced": {
		Name:        "advanced",
		Description: "Advanced Codex configuration with enhanced features",
		Config: config.Config{
			BaseURL:          "https://api.openai.com/v1",
			Model:            "code-davinci-002",
			MaxTokens:        2048,
			Temperature:      0.5,
			TopP:             0.95,
			FrequencyPenalty: 0.1,
			PresencePenalty:  0.1,
			Timeout:          60,
			RetryAttempts:    5,
			RetryDelay:       2,
			EnableStreaming:  true,
			EnableAutoSave:   true,
			LogLevel:         "debug",
			OutputFormat:     "json",
			CustomHeaders: map[string]string{
				"User-Agent": "codex-switch/1.0.0",
			},
		},
		Tags: []string{"advanced", "production"},
	},
	"development": {
		Name:        "development",
		Description: "Development-focused configuration with verbose logging",
		Config: config.Config{
			BaseURL:         "https://api.openai.com/v1",
			Model:           "code-davinci-002",
			MaxTokens:       1536,
			Temperature:     0.3,
			TopP:            0.9,
			Timeout:         45,
			RetryAttempts:   2,
			RetryDelay:      1,
			EnableStreaming: false,
			EnableAutoSave:  false,
			LogLevel:        "debug",
			OutputFormat:    "json",
		},
		Tags: []string{"development", "debug"},
	},
	"production": {
		Name:        "production",
		Description: "Production-ready configuration with optimal settings",
		Config: config.Config{
			BaseURL:          "https://api.openai.com/v1",
			Model:            "code-davinci-002",
			MaxTokens:        2048,
			Temperature:      0.2,
			TopP:             0.95,
			FrequencyPenalty: 0.0,
			PresencePenalty:  0.0,
			Timeout:          30,
			RetryAttempts:    3,
			RetryDelay:       1,
			EnableStreaming:  true,
			EnableAutoSave:   true,
			LogLevel:         "warn",
			OutputFormat:     "json",
			CustomHeaders: map[string]string{
				"User-Agent": "codex-switch/1.0.0",
			},
		},
		Tags: []string{"production", "stable"},
	},
	"creative": {
		Name:        "creative",
		Description: "High creativity configuration for experimental code generation",
		Config: config.Config{
			BaseURL:          "https://api.openai.com/v1",
			Model:            "code-davinci-002",
			MaxTokens:        2048,
			Temperature:      1.0,
			TopP:             1.0,
			FrequencyPenalty: 0.2,
			PresencePenalty:  0.3,
			Timeout:          60,
			RetryAttempts:    3,
			RetryDelay:       1,
			EnableStreaming:  true,
			EnableAutoSave:   false,
			LogLevel:         "info",
			OutputFormat:     "json",
		},
		Tags: []string{"creative", "experimental"},
	},
	"conservative": {
		Name:        "conservative",
		Description: "Conservative configuration for predictable, focused code generation",
		Config: config.Config{
			BaseURL:         "https://api.openai.com/v1",
			Model:           "code-davinci-002",
			MaxTokens:       1024,
			Temperature:     0.1,
			TopP:            0.8,
			Timeout:         30,
			RetryAttempts:   3,
			RetryDelay:      1,
			EnableStreaming: true,
			EnableAutoSave:  true,
			LogLevel:        "info",
			OutputFormat:    "json",
		},
		Tags: []string{"conservative", "predictable"},
	},
}

type Manager struct {
	templatesDir string
}

func NewManager(templatesDir string) *Manager {
	return &Manager{
		templatesDir: templatesDir,
	}
}

func (m *Manager) Initialize() error {
	if err := os.MkdirAll(m.templatesDir, 0755); err != nil {
		return fmt.Errorf("failed to create templates directory: %w", err)
	}

	// Create builtin template files if they don't exist
	for name, template := range builtinTemplates {
		templatePath := filepath.Join(m.templatesDir, name+".yaml")
		if _, err := os.Stat(templatePath); os.IsNotExist(err) {
			if err := m.SaveTemplate(&template); err != nil {
				return fmt.Errorf("failed to create builtin template '%s': %w", name, err)
			}
		}
	}

	return nil
}

func (m *Manager) ListTemplates() ([]Template, error) {
	files, err := os.ReadDir(m.templatesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Template{}, nil
		}
		return nil, fmt.Errorf("failed to read templates directory: %w", err)
	}

	var templates []Template
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".yaml" {
			continue
		}

		templateName := file.Name()[:len(file.Name())-5] // Remove .yaml extension
		template, err := m.LoadTemplate(templateName)
		if err != nil {
			continue // Skip invalid templates
		}

		templates = append(templates, *template)
	}

	return templates, nil
}

func (m *Manager) LoadTemplate(name string) (*Template, error) {
	// First check builtin templates
	if builtin, exists := builtinTemplates[name]; exists {
		return &builtin, nil
	}

	// Then check custom templates
	templatePath := filepath.Join(m.templatesDir, name+".yaml")
	data, err := os.ReadFile(templatePath)
	if err != nil {
		return nil, fmt.Errorf("template '%s' not found: %w", name, err)
	}

	var template Template
	if err := yaml.Unmarshal(data, &template); err != nil {
		return nil, fmt.Errorf("failed to parse template '%s': %w", name, err)
	}

	return &template, nil
}

func (m *Manager) SaveTemplate(template *Template) error {
	if template.Name == "" {
		return fmt.Errorf("template name cannot be empty")
	}

	templatePath := filepath.Join(m.templatesDir, template.Name+".yaml")
	
	data, err := yaml.Marshal(template)
	if err != nil {
		return fmt.Errorf("failed to marshal template: %w", err)
	}

	if err := os.WriteFile(templatePath, data, 0644); err != nil {
		return fmt.Errorf("failed to save template '%s': %w", template.Name, err)
	}

	return nil
}

func (m *Manager) DeleteTemplate(name string) error {
	// Prevent deletion of builtin templates
	if _, isBuiltin := builtinTemplates[name]; isBuiltin {
		return fmt.Errorf("cannot delete builtin template '%s'", name)
	}

	templatePath := filepath.Join(m.templatesDir, name+".yaml")
	
	if _, err := os.Stat(templatePath); os.IsNotExist(err) {
		return fmt.Errorf("template '%s' does not exist", name)
	}

	if err := os.Remove(templatePath); err != nil {
		return fmt.Errorf("failed to delete template '%s': %w", name, err)
	}

	return nil
}

func (m *Manager) TemplateExists(name string) bool {
	// Check builtin templates
	if _, exists := builtinTemplates[name]; exists {
		return true
	}

	// Check custom templates
	templatePath := filepath.Join(m.templatesDir, name+".yaml")
	_, err := os.Stat(templatePath)
	return err == nil
}

func GetBuiltinTemplateNames() []string {
	names := make([]string, 0, len(builtinTemplates))
	for name := range builtinTemplates {
		names = append(names, name)
	}
	return names
}

func GetBuiltinTemplate(name string) (*Template, bool) {
	template, exists := builtinTemplates[name]
	if !exists {
		return nil, false
	}
	return &template, true
}