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

	// Test builtin templates
	builtinNames := GetBuiltinTemplateNames()
	if len(builtinNames) == 0 {
		t.Error("Expected builtin templates to exist")
	}

	// Test loading builtin template
	template, err := manager.LoadTemplate("basic")
	if err != nil {
		t.Fatalf("Failed to load basic template: %v", err)
	}

	if template.Name != "basic" {
		t.Errorf("Expected template name 'basic', got %s", template.Name)
	}

	if template.Config.Model == "" {
		t.Error("Expected template to have a model configured")
	}

	// Test template existence
	if !manager.TemplateExists("basic") {
		t.Error("Basic template should exist")
	}

	if manager.TemplateExists("non-existent") {
		t.Error("Non-existent template should not exist")
	}

	// Test listing templates
	templates, err := manager.ListTemplates()
	if err != nil {
		t.Fatalf("Failed to list templates: %v", err)
	}

	if len(templates) < len(builtinNames) {
		t.Errorf("Expected at least %d templates, got %d", len(builtinNames), len(templates))
	}

	// Test creating custom template
	customTemplate := &Template{
		Name:        "custom-test",
		Description: "Custom test template",
		Config:      template.Config, // Use basic template config
		Tags:        []string{"test"},
	}

	err = manager.SaveTemplate(customTemplate)
	if err != nil {
		t.Fatalf("Failed to save custom template: %v", err)
	}

	// Test loading custom template
	loadedTemplate, err := manager.LoadTemplate("custom-test")
	if err != nil {
		t.Fatalf("Failed to load custom template: %v", err)
	}

	if loadedTemplate.Name != "custom-test" {
		t.Errorf("Expected template name 'custom-test', got %s", loadedTemplate.Name)
	}

	// Test deleting custom template
	err = manager.DeleteTemplate("custom-test")
	if err != nil {
		t.Fatalf("Failed to delete custom template: %v", err)
	}

	if manager.TemplateExists("custom-test") {
		t.Error("Custom template should not exist after deletion")
	}

	// Test that we can't delete builtin templates
	err = manager.DeleteTemplate("basic")
	if err == nil {
		t.Error("Should not be able to delete builtin template")
	}
}

func TestGetBuiltinTemplate(t *testing.T) {
	template, exists := GetBuiltinTemplate("basic")
	if !exists {
		t.Error("Basic template should exist")
	}

	if template.Name != "basic" {
		t.Errorf("Expected template name 'basic', got %s", template.Name)
	}

	_, exists = GetBuiltinTemplate("non-existent")
	if exists {
		t.Error("Non-existent template should not exist")
	}
}
