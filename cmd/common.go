package cmd

import (
	"fmt"
	"strings"

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/ui"
)

// Common setup function used across all commands
func setupManager() (*config.Manager, error) {
	manager, err := config.NewManager()
	if err != nil {
		return nil, err
	}

	if err := manager.Initialize(); err != nil {
		return nil, err
	}

	return manager, nil
}

// Common profile selection logic
func selectProfileInteractive(manager *config.Manager, actionType string) (string, error) {
	profiles, err := manager.ListProfiles()
	if err != nil {
		return "", err
	}

	if len(profiles) == 0 {
		ui.Warning("No profiles found. Use 'codex-switch new' to create your first profile.")
		return "", nil
	}

	profileNames := make([]string, len(profiles))
	for i, profile := range profiles {
		profileNames[i] = profile.Name
	}

	// Determine current profile for labeling and default selection
	currentProfile, _ := manager.GetCurrentProfileName()

	// Build display names with current marker, and compute default index
	defaultIndex := 0
	displayNames := make([]string, len(profileNames))
	for i, name := range profileNames {
		display := name
		if currentProfile != "" && name == currentProfile {
			display = name + " (current)"
			defaultIndex = i
		}
		displayNames[i] = display
	}

	// Add Empty Mode option for use command
	if actionType == "switch to" {
		displayNames = append(displayNames, "Empty Mode (clear all configurations)")
	}

	label := "Select profile to " + actionType
	if currentProfile != "" {
		label = fmt.Sprintf("%s (current: %s)", label, currentProfile)
	}

	selectedProfile, err := ui.PromptForSelection(label, displayNames, defaultIndex)
	if err != nil {
		return "", err
	}

	// Check if Empty Mode was selected
	if selectedProfile == "Empty Mode (clear all configurations)" {
		return "__EMPTY_MODE__", nil
	}

	// Strip the current marker if present
	selectedProfile = strings.TrimSuffix(selectedProfile, " (current)")
	return selectedProfile, nil
}
