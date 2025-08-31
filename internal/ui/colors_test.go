package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/fatih/color"
)

func TestColorFunctions(t *testing.T) {
	// Test that color functions exist and return properly formatted strings
	tests := []struct {
		name      string
		colorFunc func(...interface{}) string
		expected  string
	}{
		{"Green", Green, "test"},
		{"Yellow", Yellow, "test"},
		{"Red", Red, "test"},
		{"Blue", Blue, "test"},
		{"Cyan", Cyan, "test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.colorFunc("test")
			if result == "" {
				t.Errorf("Color function %s returned empty string", tt.name)
			}
			// The result should contain our test string
			if !strings.Contains(result, "test") {
				t.Errorf("Color function %s result '%s' does not contain 'test'", tt.name, result)
			}
		})
	}
}

func TestOutputFunctions(t *testing.T) {
	// Capture stdout for testing output functions
	tests := []struct {
		name     string
		function func(string)
		message  string
		symbol   string
	}{
		{"Success", Success, "Operation completed", "✓"},
		{"Warning", Warning, "Be careful", "⚠"},
		{"Error", Error, "Something went wrong", "✗"},
		{"Info", Info, "Information message", "ℹ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture stdout
			old := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			// Call the function
			tt.function(tt.message)

			// Restore stdout and read output
			w.Close()
			os.Stdout = old
			var buf bytes.Buffer
			buf.ReadFrom(r)
			output := buf.String()

			// Check that output contains the message
			if !strings.Contains(output, tt.message) {
				t.Errorf("%s output '%s' does not contain message '%s'", tt.name, output, tt.message)
			}

			// Check that output contains the expected symbol (when colors are disabled)
			if !strings.Contains(output, tt.symbol) {
				t.Errorf("%s output '%s' does not contain symbol '%s'", tt.name, output, tt.symbol)
			}

			// Check that output ends with newline
			if !strings.HasSuffix(output, "\n") {
				t.Errorf("%s output '%s' does not end with newline", tt.name, output)
			}
		})
	}
}

func TestColorDisabled(t *testing.T) {
	// Test behavior when colors are disabled
	color.NoColor = true
	defer func() { color.NoColor = false }()

	// Test that functions still work when colors are disabled
	result := Green("test")
	if result != "test" {
		t.Errorf("Expected 'test', got '%s' when colors disabled", result)
	}
}

func TestOutputFormat(t *testing.T) {
	// Test the format of output messages
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	Success("test message")

	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Should be in format: "symbol message\n"
	parts := strings.Split(strings.TrimSuffix(output, "\n"), " ")
	if len(parts) < 3 { // symbol + "test" + "message"
		t.Errorf("Output format incorrect: '%s'", output)
	}
}

func ExampleSuccess() {
	// Disable colors for consistent example output
	color.NoColor = true
	defer func() { color.NoColor = false }()

	Success("Operation completed successfully")
	// Output: ✓ Operation completed successfully
}

func ExampleWarning() {
	// Disable colors for consistent example output
	color.NoColor = true
	defer func() { color.NoColor = false }()

	Warning("This is a warning message")
	// Output: ⚠ This is a warning message
}

func ExampleError() {
	// Disable colors for consistent example output
	color.NoColor = true
	defer func() { color.NoColor = false }()

	Error("An error occurred")
	// Output: ✗ An error occurred
}

func ExampleInfo() {
	// Disable colors for consistent example output
	color.NoColor = true
	defer func() { color.NoColor = false }()

	Info("Here is some information")
	// Output: ℹ Here is some information
}
