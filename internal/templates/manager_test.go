package templates

import (
	"testing"
)

func TestTemplateManager(t *testing.T) {
	// Create temporary directory
	tempDir := t.TempDir()

	manager := NewManager(tempDir)

	err := manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize template manager: %v", err)
	}

	builtinNames := GetBuiltinTemplateNames()
	if len(builtinNames) == 0 {
		t.Error("Expected builtin templates to exist")
	}

	template, err := manager.LoadTemplate("default")
	if err != nil {
		t.Fatalf("Failed to load default template: %v", err)
	}

	if template.Name != "default" {
		t.Errorf("Expected template name 'default', got %s", template.Name)
	}

	if template.Config.Model == "" {
		t.Error("Expected template to have a model configured")
	}

	if !manager.TemplateExists("default") {
		t.Error("Default template should exist")
	}

	if manager.TemplateExists("non-existent") {
		t.Error("Non-existent template should not exist")
	}

	templates, err := manager.ListTemplates()
	if err != nil {
		t.Fatalf("Failed to list templates: %v", err)
	}

	if len(templates) < len(builtinNames) {
		t.Errorf("Expected at least %d templates, got %d", len(builtinNames), len(templates))
	}

	customTemplate := &Template{
		Name:        "custom-test",
		Description: "Custom test template",
		Config:      template.Config, // Use default template config
		Tags:        []string{"test"},
	}

	err = manager.SaveTemplate(customTemplate)
	if err != nil {
		t.Fatalf("Failed to save custom template: %v", err)
	}

	loadedTemplate, err := manager.LoadTemplate("custom-test")
	if err != nil {
		t.Fatalf("Failed to load custom template: %v", err)
	}

	if loadedTemplate.Name != "custom-test" {
		t.Errorf("Expected template name 'custom-test', got %s", loadedTemplate.Name)
	}

	err = manager.DeleteTemplate("custom-test")
	if err != nil {
		t.Fatalf("Failed to delete custom template: %v", err)
	}

	if manager.TemplateExists("custom-test") {
		t.Error("Custom template should not exist after deletion")
	}

	err = manager.DeleteTemplate("default")
	if err == nil {
		t.Error("Should not be able to delete builtin template")
	}
}

func TestGetBuiltinTemplate(t *testing.T) {
	template, exists := GetBuiltinTemplate("default")
	if !exists {
		t.Error("Default template should exist")
	}

	if template.Name != "default" {
		t.Errorf("Expected template name 'default', got %s", template.Name)
	}

	_, exists = GetBuiltinTemplate("non-existent")
	if exists {
		t.Error("Non-existent template should not exist")
	}
}
