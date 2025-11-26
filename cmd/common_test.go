package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/HoBeedzc/codex-switch/internal/config"
)

func TestSetupManager(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "codex-switch-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	manager, err := setupManager()
	if err != nil {
		t.Fatalf("setupManager() failed: %v", err)
	}

	if manager == nil {
		t.Error("setupManager() returned nil manager")
	}

	// Verify that the config directory was created
	configDir := filepath.Join(tempDir, config.ConfigDirName)
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		t.Errorf("Config directory was not created at %s", configDir)
	}
}

func TestSelectProfileInteractive(t *testing.T) {
	// Create temporary directory for test
	tempDir, err := os.MkdirTemp("", "codex-switch-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	// Create manager and initialize
	manager, err := config.NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	err = manager.Initialize()
	if err != nil {
		t.Fatalf("Failed to initialize manager: %v", err)
	}

	t.Run("NoProfiles", func(t *testing.T) {
		// Test with no profiles - should return empty string and no error
		selectedProfile, err := selectProfileInteractive(manager, "test")
		if err != nil {
			t.Errorf("selectProfileInteractive() with no profiles failed: %v", err)
		}
		if selectedProfile != "" {
			t.Errorf("Expected empty string, got %s", selectedProfile)
		}
	})

	t.Run("WithProfiles", func(t *testing.T) {
		// Create test profiles
		profile1 := &config.Profile{
			Name:        "test-profile-1",
			Description: "Test Profile 1",
		}
		profile2 := &config.Profile{
			Name:        "test-profile-2",
			Description: "Test Profile 2",
		}

		err = manager.SaveProfile(profile1)
		if err != nil {
			t.Fatalf("Failed to save profile1: %v", err)
		}

		err = manager.SaveProfile(profile2)
		if err != nil {
			t.Fatalf("Failed to save profile2: %v", err)
		}

		// Test that profiles are available
		profiles, err := manager.ListProfiles()
		if err != nil {
			t.Fatalf("Failed to list profiles: %v", err)
		}

		if len(profiles) != 2 {
			t.Errorf("Expected 2 profiles, got %d", len(profiles))
		}

		// Note: We can't fully test the interactive selection without mocking the UI,
		// but we can verify the function handles profiles correctly up to the point
		// where it would prompt the user
	})
}

func TestSetupManagerFailure(t *testing.T) {
	// Test setupManager failure by using invalid directory permissions
	if os.Getuid() == 0 {
		t.Skip("Skipping permission test when running as root")
	}

	// Create directory with no write permissions
	tempDir, err := os.MkdirTemp("", "codex-switch-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	restrictedDir := filepath.Join(tempDir, "restricted")
	err = os.MkdirAll(restrictedDir, 0444) // Read-only
	if err != nil {
		t.Fatalf("Failed to create restricted dir: %v", err)
	}

	// Set temporary home directory to restricted directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", restrictedDir)
	defer os.Setenv("HOME", oldHome)

	// This should fail due to permission issues
	manager, err := setupManager()
	if err == nil {
		t.Error("Expected setupManager() to fail with permission error, but it succeeded")
	}
	if manager != nil {
		t.Error("Expected nil manager on failure")
	}
}

// Benchmark for setupManager performance
func BenchmarkSetupManager(b *testing.B) {
	// Create temporary directory for benchmark
	tempDir, err := os.MkdirTemp("", "codex-switch-bench")
	if err != nil {
		b.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Set temporary home directory
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tempDir)
	defer os.Setenv("HOME", oldHome)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := setupManager()
		if err != nil {
			b.Fatalf("setupManager() failed: %v", err)
		}
	}
}
