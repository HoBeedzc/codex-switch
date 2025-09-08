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
	"default": {
		Name:        "default",
		Description: "Default Codex configuration for general use",
		Config: config.Config{
			BaseURL:                "https://api.openai.com/v1",
			Model:                  "gpt-5",
			LogLevel:               "info",
			OutputFormat:           "json",
			ModelReasoningEffort:   "high",
			DisableResponseStorage: true,
			OpenAIAPIKey:           "",
		},
		Tags: []string{"general", "default"},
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

// IsBuiltinTemplate returns true if the given name is a builtin template
func (m *Manager) IsBuiltinTemplate(name string) bool {
	_, exists := builtinTemplates[name]
	return exists
}

// CopyTemplate creates a copy of a template with a new name
// Allows copying from builtin templates to custom templates
// Prevents overwriting builtin templates
func (m *Manager) CopyTemplate(srcName, destName string) error {
	// Validate input parameters
	if srcName == "" || destName == "" {
		return fmt.Errorf("source and destination names cannot be empty")
	}

	if srcName == destName {
		return fmt.Errorf("source and destination names cannot be the same")
	}

	// Check if source template exists
	if !m.TemplateExists(srcName) {
		return fmt.Errorf("template '%s' does not exist", srcName)
	}

	// Prevent overwriting builtin templates
	if m.IsBuiltinTemplate(destName) {
		return fmt.Errorf("cannot overwrite built-in template '%s'", destName)
	}

	// Check if destination already exists (should be handled by command layer)
	destPath := filepath.Join(m.templatesDir, destName+".yaml")
	if _, err := os.Stat(destPath); err == nil {
		return fmt.Errorf("destination template '%s' already exists", destName)
	}

	// Load source template
	srcTemplate, err := m.LoadTemplate(srcName)
	if err != nil {
		return fmt.Errorf("failed to load source template '%s': %w", srcName, err)
	}

	// Create destination template with new name
	destTemplate := *srcTemplate
	destTemplate.Name = destName

	// Save the destination template
	if err := m.SaveTemplate(&destTemplate); err != nil {
		return fmt.Errorf("failed to save copied template '%s': %w", destName, err)
	}

	return nil
}

// RenameTemplate renames a template from oldName to newName
// Prevents renaming builtin templates
// Prevents renaming to builtin template names
func (m *Manager) RenameTemplate(oldName, newName string) error {
	// Validate input parameters
	if oldName == "" || newName == "" {
		return fmt.Errorf("old and new names cannot be empty")
	}

	if oldName == newName {
		return fmt.Errorf("old and new names cannot be the same")
	}

	// Prevent renaming builtin templates
	if m.IsBuiltinTemplate(oldName) {
		return fmt.Errorf("cannot rename built-in template")
	}

	// Check if source template exists
	if !m.TemplateExists(oldName) {
		return fmt.Errorf("template '%s' does not exist", oldName)
	}

	// Prevent renaming to builtin template names
	if m.IsBuiltinTemplate(newName) {
		return fmt.Errorf("cannot overwrite built-in template '%s'", newName)
	}

	// Check if new name already exists (should be handled by command layer)
	newPath := filepath.Join(m.templatesDir, newName+".yaml")
	if _, err := os.Stat(newPath); err == nil {
		return fmt.Errorf("template '%s' already exists", newName)
	}

	// Load the template
	template, err := m.LoadTemplate(oldName)
	if err != nil {
		return fmt.Errorf("failed to load template '%s': %w", oldName, err)
	}

	// Update the template name
	template.Name = newName

	// Save with new name
	if err := m.SaveTemplate(template); err != nil {
		return fmt.Errorf("failed to save renamed template '%s': %w", newName, err)
	}

	// Remove old template file (only for custom templates)
	oldPath := filepath.Join(m.templatesDir, oldName+".yaml")
	if err := os.Remove(oldPath); err != nil {
		// Try to cleanup the new file if old file removal fails
		_ = os.Remove(newPath)
		return fmt.Errorf("failed to remove old template file '%s': %w", oldName, err)
	}

	return nil
}
