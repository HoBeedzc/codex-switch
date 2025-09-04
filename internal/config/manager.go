package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	ConfigDirName    = ".codex-switch"
	ProfilesDirName  = "profiles"
	TemplatesDirName = "templates"
	StateFileName    = "state.yaml"
	ConfigFileName   = "config.yaml"
	HistoryFileName  = "history.yaml"
	BackupDirName    = "backups"
	ExportExtension  = ".cxs"
)

type Config struct {
	APIKey              string            `yaml:"api_key,omitempty"`
	BaseURL             string            `yaml:"base_url,omitempty"`
	Model               string            `yaml:"model,omitempty"`
	MaxTokens           int               `yaml:"max_tokens,omitempty"`
	Temperature         float64           `yaml:"temperature,omitempty"`
	TopP                float64           `yaml:"top_p,omitempty"`
	FrequencyPenalty    float64           `yaml:"frequency_penalty,omitempty"`
	PresencePenalty     float64           `yaml:"presence_penalty,omitempty"`
	SystemPrompt        string            `yaml:"system_prompt,omitempty"`
	CustomHeaders       map[string]string `yaml:"custom_headers,omitempty"`
	Timeout             int               `yaml:"timeout,omitempty"`
	RetryAttempts       int               `yaml:"retry_attempts,omitempty"`
	RetryDelay          int               `yaml:"retry_delay,omitempty"`
	LogLevel            string            `yaml:"log_level,omitempty"`
	OutputFormat        string            `yaml:"output_format,omitempty"`
	EnableStreaming     bool              `yaml:"enable_streaming,omitempty"`
	EnableAutoSave         bool              `yaml:"enable_auto_save,omitempty"`
	ModelReasoningEffort   string            `yaml:"model_reasoning_effort,omitempty"`
	DisableResponseStorage bool              `yaml:"disable_response_storage,omitempty"`
	WorkspaceSettings      map[string]any    `yaml:"workspace_settings,omitempty"`
	PluginConfiguration    map[string]any    `yaml:"plugin_configuration,omitempty"`
}

type Profile struct {
	Name        string    `yaml:"name"`
	Description string    `yaml:"description,omitempty"`
	Config      Config    `yaml:"config"`
	CreatedAt   time.Time `yaml:"created_at"`
	UpdatedAt   time.Time `yaml:"updated_at"`
	Tags        []string  `yaml:"tags,omitempty"`
}

type State struct {
	CurrentProfile string    `yaml:"current_profile,omitempty"`
	LastUpdated    time.Time `yaml:"last_updated"`
	Version        string    `yaml:"version"`
}

type HistoryEntry struct {
	Profile   string    `yaml:"profile"`
	Action    string    `yaml:"action"`
	Timestamp time.Time `yaml:"timestamp"`
	Details   string    `yaml:"details,omitempty"`
}

type History struct {
	Entries []HistoryEntry `yaml:"entries"`
}

type Manager struct {
	baseDir      string
	profilesDir  string
	templatesDir string
	stateFile    string
	historyFile  string
	backupDir    string
}

func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	baseDir := filepath.Join(homeDir, ConfigDirName)
	profilesDir := filepath.Join(baseDir, ProfilesDirName)
	templatesDir := filepath.Join(baseDir, TemplatesDirName)
	backupDir := filepath.Join(baseDir, BackupDirName)
	stateFile := filepath.Join(baseDir, StateFileName)
	historyFile := filepath.Join(baseDir, HistoryFileName)

	manager := &Manager{
		baseDir:      baseDir,
		profilesDir:  profilesDir,
		templatesDir: templatesDir,
		stateFile:    stateFile,
		historyFile:  historyFile,
		backupDir:    backupDir,
	}

	return manager, nil
}

func (m *Manager) Initialize() error {
	dirs := []string{
		m.baseDir,
		m.profilesDir,
		m.templatesDir,
		m.backupDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Initialize state file if it doesn't exist
	if _, err := os.Stat(m.stateFile); os.IsNotExist(err) {
		state := State{
			Version:     "1.0.0",
			LastUpdated: time.Now(),
		}
		if err := m.saveState(state); err != nil {
			return fmt.Errorf("failed to initialize state file: %w", err)
		}
	}

	// Initialize history file if it doesn't exist
	if _, err := os.Stat(m.historyFile); os.IsNotExist(err) {
		history := History{Entries: []HistoryEntry{}}
		if err := m.saveHistory(history); err != nil {
			return fmt.Errorf("failed to initialize history file: %w", err)
		}
	}

	return nil
}

func (m *Manager) GetConfigDir() string {
	return m.baseDir
}

func (m *Manager) GetProfilesDir() string {
	return m.profilesDir
}

func (m *Manager) GetTemplatesDir() string {
	return m.templatesDir
}

func (m *Manager) GetCurrentProfile() (*Profile, error) {
	state, err := m.loadState()
	if err != nil {
		return nil, err
	}

	if state.CurrentProfile == "" {
		return nil, fmt.Errorf("no profile is currently active")
	}

	return m.LoadProfile(state.CurrentProfile)
}

func (m *Manager) GetCurrentProfileName() (string, error) {
	state, err := m.loadState()
	if err != nil {
		return "", err
	}

	return state.CurrentProfile, nil
}

func (m *Manager) SetCurrentProfile(name string) error {
	// Verify the profile exists
	if _, err := m.LoadProfile(name); err != nil {
		return fmt.Errorf("profile '%s' not found: %w", name, err)
	}

	state, err := m.loadState()
	if err != nil {
		state = State{Version: "1.0.0"}
	}

	state.CurrentProfile = name
	state.LastUpdated = time.Now()

	if err := m.saveState(state); err != nil {
		return fmt.Errorf("failed to set current profile: %w", err)
	}

	// Add to history
	m.addHistoryEntry(name, "switch", fmt.Sprintf("Switched to profile '%s'", name))

	return nil
}

func (m *Manager) ListProfiles() ([]Profile, error) {
	files, err := os.ReadDir(m.profilesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []Profile{}, nil
		}
		return nil, fmt.Errorf("failed to read profiles directory: %w", err)
	}

	var profiles []Profile
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".yaml") {
			continue
		}

		profileName := strings.TrimSuffix(file.Name(), ".yaml")
		profile, err := m.LoadProfile(profileName)
		if err != nil {
			continue // Skip invalid profiles
		}

		profiles = append(profiles, *profile)
	}

	// Sort by name
	sort.Slice(profiles, func(i, j int) bool {
		return profiles[i].Name < profiles[j].Name
	})

	return profiles, nil
}

func (m *Manager) LoadProfile(name string) (*Profile, error) {
	if name == "" {
		return nil, fmt.Errorf("profile name cannot be empty")
	}

	profilePath := filepath.Join(m.profilesDir, name+".yaml")
	data, err := os.ReadFile(profilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read profile '%s': %w", name, err)
	}

	var profile Profile
	if err := yaml.Unmarshal(data, &profile); err != nil {
		return nil, fmt.Errorf("failed to parse profile '%s': %w", name, err)
	}

	return &profile, nil
}

func (m *Manager) SaveProfile(profile *Profile) error {
	if profile.Name == "" {
		return fmt.Errorf("profile name cannot be empty")
	}

	// Update timestamps
	if profile.CreatedAt.IsZero() {
		profile.CreatedAt = time.Now()
	}
	profile.UpdatedAt = time.Now()

	profilePath := filepath.Join(m.profilesDir, profile.Name+".yaml")

	// Create backup if profile exists
	if _, err := os.Stat(profilePath); err == nil {
		if err := m.createBackup(profile.Name); err != nil {
			return fmt.Errorf("failed to create backup: %w", err)
		}
	}

	data, err := yaml.Marshal(profile)
	if err != nil {
		return fmt.Errorf("failed to marshal profile: %w", err)
	}

	if err := os.WriteFile(profilePath, data, 0644); err != nil {
		return fmt.Errorf("failed to save profile '%s': %w", profile.Name, err)
	}

	// Add to history
	m.addHistoryEntry(profile.Name, "save", fmt.Sprintf("Saved profile '%s'", profile.Name))

	return nil
}

func (m *Manager) DeleteProfile(name string) error {
	if name == "" {
		return fmt.Errorf("profile name cannot be empty")
	}

	profilePath := filepath.Join(m.profilesDir, name+".yaml")

	// Check if profile exists
	if _, err := os.Stat(profilePath); os.IsNotExist(err) {
		return fmt.Errorf("profile '%s' does not exist", name)
	}

	// Create backup before deletion
	if err := m.createBackup(name); err != nil {
		return fmt.Errorf("failed to create backup before deletion: %w", err)
	}

	// Check if this is the current profile
	currentProfile, _ := m.GetCurrentProfileName()
	if currentProfile == name {
		// Clear current profile
		state, err := m.loadState()
		if err != nil {
			state = State{Version: "1.0.0"}
		}
		state.CurrentProfile = ""
		state.LastUpdated = time.Now()
		m.saveState(state)
	}

	if err := os.Remove(profilePath); err != nil {
		return fmt.Errorf("failed to delete profile '%s': %w", name, err)
	}

	// Add to history
	m.addHistoryEntry(name, "delete", fmt.Sprintf("Deleted profile '%s'", name))

	return nil
}

func (m *Manager) CopyProfile(srcName, destName string) error {
	if srcName == "" || destName == "" {
		return fmt.Errorf("profile names cannot be empty")
	}

	if srcName == destName {
		return fmt.Errorf("source and destination profile names cannot be the same")
	}

	// Check if destination already exists
	destPath := filepath.Join(m.profilesDir, destName+".yaml")
	if _, err := os.Stat(destPath); err == nil {
		return fmt.Errorf("profile '%s' already exists", destName)
	}

	// Load source profile
	srcProfile, err := m.LoadProfile(srcName)
	if err != nil {
		return fmt.Errorf("failed to load source profile: %w", err)
	}

	// Create new profile with different name
	destProfile := *srcProfile
	destProfile.Name = destName
	destProfile.CreatedAt = time.Now()
	destProfile.UpdatedAt = time.Now()

	if err := m.SaveProfile(&destProfile); err != nil {
		return fmt.Errorf("failed to save copied profile: %w", err)
	}

	// Add to history
	m.addHistoryEntry(destName, "copy", fmt.Sprintf("Copied profile from '%s' to '%s'", srcName, destName))

	return nil
}

func (m *Manager) RenameProfile(oldName, newName string) error {
	if oldName == "" || newName == "" {
		return fmt.Errorf("profile names cannot be empty")
	}

	if oldName == newName {
		return fmt.Errorf("old and new profile names cannot be the same")
	}

	// Check if new name already exists
	newPath := filepath.Join(m.profilesDir, newName+".yaml")
	if _, err := os.Stat(newPath); err == nil {
		return fmt.Errorf("profile '%s' already exists", newName)
	}

	// Load the profile
	profile, err := m.LoadProfile(oldName)
	if err != nil {
		return fmt.Errorf("failed to load profile: %w", err)
	}

	// Update profile name
	profile.Name = newName
	profile.UpdatedAt = time.Now()

	// Save with new name
	if err := m.SaveProfile(profile); err != nil {
		return fmt.Errorf("failed to save renamed profile: %w", err)
	}

	// Update current profile if it was the renamed one
	currentProfile, _ := m.GetCurrentProfileName()
	if currentProfile == oldName {
		if err := m.SetCurrentProfile(newName); err != nil {
			return fmt.Errorf("failed to update current profile reference: %w", err)
		}
	}

	// Delete old profile file
	oldPath := filepath.Join(m.profilesDir, oldName+".yaml")
	if err := os.Remove(oldPath); err != nil {
		return fmt.Errorf("failed to remove old profile file: %w", err)
	}

	// Add to history
	m.addHistoryEntry(newName, "rename", fmt.Sprintf("Renamed profile from '%s' to '%s'", oldName, newName))

	return nil
}

func (m *Manager) loadState() (State, error) {
	var state State

	data, err := os.ReadFile(m.stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return State{Version: "1.0.0", LastUpdated: time.Now()}, nil
		}
		return state, fmt.Errorf("failed to read state file: %w", err)
	}

	if err := yaml.Unmarshal(data, &state); err != nil {
		return state, fmt.Errorf("failed to parse state file: %w", err)
	}

	return state, nil
}

func (m *Manager) saveState(state State) error {
	data, err := yaml.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	return os.WriteFile(m.stateFile, data, 0644)
}

func (m *Manager) createBackup(profileName string) error {
	srcPath := filepath.Join(m.profilesDir, profileName+".yaml")
	timestamp := time.Now().Format("20060102_150405")
	backupName := fmt.Sprintf("%s_%s.yaml", profileName, timestamp)
	backupPath := filepath.Join(m.backupDir, backupName)

	data, err := os.ReadFile(srcPath)
	if err != nil {
		return err
	}

	return os.WriteFile(backupPath, data, 0644)
}

func (m *Manager) addHistoryEntry(profile, action, details string) {
	history, err := m.loadHistory()
	if err != nil {
		history = History{Entries: []HistoryEntry{}}
	}

	entry := HistoryEntry{
		Profile:   profile,
		Action:    action,
		Timestamp: time.Now(),
		Details:   details,
	}

	history.Entries = append(history.Entries, entry)

	// Keep only last 100 entries
	if len(history.Entries) > 100 {
		history.Entries = history.Entries[len(history.Entries)-100:]
	}

	m.saveHistory(history)
}

func (m *Manager) loadHistory() (History, error) {
	var history History

	data, err := os.ReadFile(m.historyFile)
	if err != nil {
		if os.IsNotExist(err) {
			return History{Entries: []HistoryEntry{}}, nil
		}
		return history, fmt.Errorf("failed to read history file: %w", err)
	}

	if err := yaml.Unmarshal(data, &history); err != nil {
		return history, fmt.Errorf("failed to parse history file: %w", err)
	}

	return history, nil
}

func (m *Manager) saveHistory(history History) error {
	data, err := yaml.Marshal(history)
	if err != nil {
		return fmt.Errorf("failed to marshal history: %w", err)
	}

	return os.WriteFile(m.historyFile, data, 0644)
}

func (m *Manager) GetHistory() ([]HistoryEntry, error) {
	history, err := m.loadHistory()
	if err != nil {
		return nil, err
	}

	// Return in reverse order (newest first)
	entries := make([]HistoryEntry, len(history.Entries))
	copy(entries, history.Entries)

	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}

	return entries, nil
}

// ProfileExists checks if a profile with the given name exists
func (m *Manager) ProfileExists(name string) bool {
	profilePath := filepath.Join(m.profilesDir, name+".yaml")
	_, err := os.Stat(profilePath)
	return err == nil
}

// GetEmptyConfig returns an empty configuration template
func (m *Manager) GetEmptyConfig() Config {
	return Config{
		BaseURL:                "https://api.codex.com/v1",
		Model:                  "gpt-5",
		LogLevel:               "info",
		OutputFormat:           "json",
		EnableStreaming:        true,
		EnableAutoSave:         true,
		ModelReasoningEffort:   "high",
		DisableResponseStorage: true,
	}
}
