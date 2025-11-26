package config

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	ConfigDirName       = ".codex-switch"
	ProfilesDirName     = "profiles"
	TemplatesDirName    = "templates"
	StateFileName       = "state.yaml"
	ConfigFileName      = "config.yaml"
	HistoryFileName     = "history.yaml"
	UpdateCacheFileName = "update_cache.yaml"
	ExportExtension     = ".cxs"

	// GitHub repository info for update checking
	GitHubRepoOwner = "HoBeedzc"
	GitHubRepoName  = "codex-switch"
	GitHubAPIURL    = "https://api.github.com/repos/" + GitHubRepoOwner + "/" + GitHubRepoName + "/releases/latest"

	// Default update check interval
	DefaultCheckIntervalHours = 24
)

type Config struct {
	APIKey                 string `yaml:"api_key,omitempty"`
	BaseURL                string `yaml:"base_url,omitempty"`
	Model                  string `yaml:"model,omitempty"`
	ModelReasoningEffort   string `yaml:"model_reasoning_effort,omitempty"`
	DisableResponseStorage bool   `yaml:"disable_response_storage"`
	RequiresOpenAIAuth     bool   `yaml:"requires_openai_auth"`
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
	CurrentProfile  string    `yaml:"current_profile,omitempty"`
	PreviousProfile string    `yaml:"previous_profile,omitempty"`
	LastUpdated     time.Time `yaml:"last_updated"`
	Version         string    `yaml:"version"`
}

type HistoryEntry struct {
	Profile   string    `yaml:"profile" json:"profile"`
	Action    string    `yaml:"action" json:"action"`
	Timestamp time.Time `yaml:"timestamp" json:"timestamp"`
	Details   string    `yaml:"details,omitempty" json:"details,omitempty"`
}

type History struct {
	Entries []HistoryEntry `yaml:"entries"`
}

// UpdateCache stores the last update check result
type UpdateCache struct {
	LastCheckTime      time.Time `yaml:"last_check_time"`
	LatestVersion      string    `yaml:"latest_version"`
	CheckIntervalHours int       `yaml:"check_interval_hours"`
}

// GitHubRelease represents the GitHub release API response
type GitHubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	PublishedAt string        `json:"published_at"`
	Assets      []GitHubAsset `json:"assets"`
}

// GitHubAsset represents a release asset
type GitHubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type Manager struct {
	baseDir         string
	profilesDir     string
	templatesDir    string
	stateFile       string
	historyFile     string
	updateCacheFile string
}

func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}

	baseDir := filepath.Join(homeDir, ConfigDirName)
	profilesDir := filepath.Join(baseDir, ProfilesDirName)
	templatesDir := filepath.Join(baseDir, TemplatesDirName)
	stateFile := filepath.Join(baseDir, StateFileName)
	historyFile := filepath.Join(baseDir, HistoryFileName)
	updateCacheFile := filepath.Join(baseDir, UpdateCacheFileName)

	manager := &Manager{
		baseDir:         baseDir,
		profilesDir:     profilesDir,
		templatesDir:    templatesDir,
		stateFile:       stateFile,
		historyFile:     historyFile,
		updateCacheFile: updateCacheFile,
	}

	return manager, nil
}

func (m *Manager) Initialize() error {
	dirs := []string{
		m.baseDir,
		m.profilesDir,
		m.templatesDir,
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0700); err != nil {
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

func (m *Manager) GetPreviousProfileName() (string, error) {
	state, err := m.loadState()
	if err != nil {
		return "", err
	}

	return state.PreviousProfile, nil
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

	// Save current profile as previous profile before switching
	if state.CurrentProfile != "" && state.CurrentProfile != name {
		state.PreviousProfile = state.CurrentProfile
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

// ClearCurrentProfile clears the current profile state (for empty mode)
func (m *Manager) ClearCurrentProfile() error {
	state, err := m.loadState()
	if err != nil {
		state = State{Version: "1.0.0"}
	}

	// Save current profile as previous profile before clearing
	if state.CurrentProfile != "" {
		state.PreviousProfile = state.CurrentProfile
	}

	state.CurrentProfile = ""
	state.LastUpdated = time.Now()

	if err := m.saveState(state); err != nil {
		return fmt.Errorf("failed to clear current profile: %w", err)
	}

	// Add to history
	m.addHistoryEntry("", "clear", "Cleared current profile (empty mode)")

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

	data, err := yaml.Marshal(profile)
	if err != nil {
		return fmt.Errorf("failed to marshal profile: %w", err)
	}

	// Use 0600 permissions for profiles containing API keys for enhanced security
	fileMode := os.FileMode(0600)
	if profile.Config.APIKey == "" {
		fileMode = 0644 // Relaxed permissions for profiles without sensitive data
	}

	if err := os.WriteFile(profilePath, data, fileMode); err != nil {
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
		ModelReasoningEffort:   "high",
		DisableResponseStorage: true,
		RequiresOpenAIAuth:     true,
	}
}

// LoadUpdateCache loads the update cache from file
func (m *Manager) LoadUpdateCache() (*UpdateCache, error) {
	data, err := os.ReadFile(m.updateCacheFile)
	if err != nil {
		if os.IsNotExist(err) {
			return &UpdateCache{
				CheckIntervalHours: DefaultCheckIntervalHours,
			}, nil
		}
		return nil, fmt.Errorf("failed to read update cache: %w", err)
	}

	var cache UpdateCache
	if err := yaml.Unmarshal(data, &cache); err != nil {
		return nil, fmt.Errorf("failed to parse update cache: %w", err)
	}

	// Set default interval if not set
	if cache.CheckIntervalHours <= 0 {
		cache.CheckIntervalHours = DefaultCheckIntervalHours
	}

	return &cache, nil
}

// SaveUpdateCache saves the update cache to file
func (m *Manager) SaveUpdateCache(cache *UpdateCache) error {
	data, err := yaml.Marshal(cache)
	if err != nil {
		return fmt.Errorf("failed to marshal update cache: %w", err)
	}

	return os.WriteFile(m.updateCacheFile, data, 0644)
}

// ShouldCheckUpdate determines if an update check is needed based on cache
func (m *Manager) ShouldCheckUpdate() bool {
	cache, err := m.LoadUpdateCache()
	if err != nil {
		return true // Check if cache is corrupted
	}

	if cache.LastCheckTime.IsZero() {
		return true // Never checked before
	}

	elapsed := time.Since(cache.LastCheckTime)
	return elapsed.Hours() >= float64(cache.CheckIntervalHours)
}

// GetCachedLatestVersion returns the cached latest version without making network request
func (m *Manager) GetCachedLatestVersion() string {
	cache, err := m.LoadUpdateCache()
	if err != nil {
		return ""
	}
	return cache.LatestVersion
}

// CheckForUpdate checks GitHub for the latest version and updates the cache
// Returns the latest version and whether an update is available
func (m *Manager) CheckForUpdate(currentVersion string) (latestVersion string, hasUpdate bool, err error) {
	release, err := m.fetchLatestRelease()
	if err != nil {
		return "", false, err
	}

	latestVersion = strings.TrimPrefix(release.TagName, "v")

	// Update cache
	cache := &UpdateCache{
		LastCheckTime:      time.Now(),
		LatestVersion:      latestVersion,
		CheckIntervalHours: DefaultCheckIntervalHours,
	}
	m.SaveUpdateCache(cache)

	// Compare versions
	hasUpdate = compareVersions(currentVersion, latestVersion) < 0

	return latestVersion, hasUpdate, nil
}

// GetLatestRelease fetches the latest release info from GitHub (exported for update command)
func (m *Manager) GetLatestRelease() (*GitHubRelease, error) {
	return m.fetchLatestRelease()
}

// fetchLatestRelease fetches the latest release info from GitHub
func (m *Manager) fetchLatestRelease() (*GitHubRelease, error) {
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", GitHubAPIURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "codex-switch")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var release GitHubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &release, nil
}

// compareVersions compares two semantic versions
// Returns: -1 if v1 < v2, 0 if v1 == v2, 1 if v1 > v2
func compareVersions(v1, v2 string) int {
	v1 = strings.TrimPrefix(v1, "v")
	v2 = strings.TrimPrefix(v2, "v")

	parts1 := strings.Split(v1, ".")
	parts2 := strings.Split(v2, ".")

	for len(parts1) < 3 {
		parts1 = append(parts1, "0")
	}
	for len(parts2) < 3 {
		parts2 = append(parts2, "0")
	}

	for i := 0; i < 3; i++ {
		var n1, n2 int
		fmt.Sscanf(parts1[i], "%d", &n1)
		fmt.Sscanf(parts2[i], "%d", &n2)

		if n1 < n2 {
			return -1
		}
		if n1 > n2 {
			return 1
		}
	}

	return 0
}
