package cmd

import (
	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/ui"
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

	selectedProfile, err := ui.PromptForSelection("Select profile to "+actionType, profileNames, 0)
	if err != nil {
		return "", err
	}

	return selectedProfile, nil
}
