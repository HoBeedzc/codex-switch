package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hobee/codex-switch/internal/config"
	"github.com/hobee/codex-switch/internal/exporter"
	"github.com/hobee/codex-switch/internal/importer"
	"github.com/hobee/codex-switch/internal/tester"
)

//go:embed assets/*
var staticAssets embed.FS

// handleStatic serves static files
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	// Remove leading slash and add assets prefix
	filePath := "assets" + path

	// Check if file exists in embedded assets
	content, err := staticAssets.ReadFile(filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Set appropriate content type
	ext := filepath.Ext(path)
	switch ext {
	case ".html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case ".css":
		w.Header().Set("Content-Type", "text/css")
	case ".js":
		w.Header().Set("Content-Type", "application/javascript")
	case ".ico":
		w.Header().Set("Content-Type", "image/x-icon")
	case ".png":
		w.Header().Set("Content-Type", "image/png")
	case ".jpg", ".jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
	case ".svg":
		w.Header().Set("Content-Type", "image/svg+xml")
	}

	// Set cache headers for static assets (except HTML)
	if ext != ".html" {
		w.Header().Set("Cache-Control", "public, max-age=3600") // 1 hour
	}

	w.Write(content)
}

// handleProfiles handles /api/profiles (GET, POST)
func (s *Server) handleProfiles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleGetProfiles(w, r)
	case http.MethodPost:
		s.handleCreateProfile(w, r)
	default:
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// handleProfilesWithName handles /api/profiles/{name} (GET, PUT, DELETE, POST for activation)
func (s *Server) handleProfilesWithName(w http.ResponseWriter, r *http.Request) {
	// Extract profile name from URL
	path := strings.TrimPrefix(r.URL.Path, "/api/profiles/")
	parts := strings.Split(path, "/")

	if len(parts) == 0 || parts[0] == "" {
		s.writeError(w, http.StatusBadRequest, "Profile name required")
		return
	}

	profileName := parts[0]

	// Check for special actions
	if len(parts) > 1 {
		action := parts[1]
		switch action {
		case "activate":
			if r.Method == http.MethodPost {
				s.handleActivateProfile(w, r, profileName)
				return
			}
		}
		s.writeError(w, http.StatusBadRequest, "Unknown action")
		return
	}

	// Handle standard CRUD operations
	switch r.Method {
	case http.MethodGet:
		s.handleGetProfile(w, r, profileName)
	case http.MethodPut:
		s.handleUpdateProfile(w, r, profileName)
	case http.MethodDelete:
		s.handleDeleteProfile(w, r, profileName)
	default:
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// handleGetProfiles returns all profiles
func (s *Server) handleGetProfiles(w http.ResponseWriter, r *http.Request) {
	profiles, err := s.manager.ListProfiles()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list profiles: %v", err))
		return
	}

	// Get current profile for additional context
	currentProfile, _ := s.manager.GetCurrentProfileName()

	// Add current status to each profile
	result := make([]map[string]interface{}, len(profiles))
	for i, profile := range profiles {
		profileData := map[string]interface{}{
			"name":        profile.Name,
			"description": profile.Description,
			"config":      s.sanitizeConfig(profile.Config),
			"created_at":  profile.CreatedAt,
			"updated_at":  profile.UpdatedAt,
			"tags":        profile.Tags,
			"is_current":  profile.Name == currentProfile,
		}
		result[i] = profileData
	}

	s.writeSuccess(w, "Profiles retrieved successfully", result)
}

// handleGetProfile returns a specific profile
func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request, name string) {
	profile, err := s.manager.LoadProfile(name)
	if err != nil {
		s.writeError(w, http.StatusNotFound, fmt.Sprintf("Profile not found: %v", err))
		return
	}

	// Get current profile status
	currentProfile, _ := s.manager.GetCurrentProfileName()

	result := map[string]interface{}{
		"name":        profile.Name,
		"description": profile.Description,
		"config":      s.sanitizeConfig(profile.Config),
		"created_at":  profile.CreatedAt,
		"updated_at":  profile.UpdatedAt,
		"tags":        profile.Tags,
		"is_current":  profile.Name == currentProfile,
	}

	s.writeSuccess(w, "Profile retrieved successfully", result)
}

// handleCreateProfile creates a new profile
func (s *Server) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
	var requestData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid JSON: %v", err))
		return
	}

	// Extract profile data
	profile, err := s.parseProfileFromRequest(requestData)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid profile data: %v", err))
		return
	}

	// Check if profile already exists
	if s.manager.ProfileExists(profile.Name) {
		s.writeError(w, http.StatusConflict, "Profile already exists")
		return
	}

	// Save profile
	if err := s.manager.SaveProfile(&profile); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create profile: %v", err))
		return
	}

	s.writeSuccess(w, "Profile created successfully", map[string]string{"name": profile.Name})
}

// handleUpdateProfile updates an existing profile
func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request, name string) {
	// Check if profile exists
	if !s.manager.ProfileExists(name) {
		s.writeError(w, http.StatusNotFound, "Profile not found")
		return
	}

	var requestData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid JSON: %v", err))
		return
	}

	// Parse profile data
	profile, err := s.parseProfileFromRequest(requestData)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid profile data: %v", err))
		return
	}

	// Ensure name matches URL parameter
	profile.Name = name

	// Save profile
	if err := s.manager.SaveProfile(&profile); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update profile: %v", err))
		return
	}

	s.writeSuccess(w, "Profile updated successfully", map[string]string{"name": profile.Name})
}

// handleDeleteProfile deletes a profile
func (s *Server) handleDeleteProfile(w http.ResponseWriter, r *http.Request, name string) {
	if err := s.manager.DeleteProfile(name); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete profile: %v", err))
		return
	}

	s.writeSuccess(w, "Profile deleted successfully", map[string]string{"name": name})
}

// handleActivateProfile activates a profile
func (s *Server) handleActivateProfile(w http.ResponseWriter, r *http.Request, name string) {
	if err := s.manager.SetCurrentProfile(name); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to activate profile: %v", err))
		return
	}

	s.writeSuccess(w, "Profile activated successfully", map[string]string{"name": name})
}

// handleState returns current system state
func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	currentProfile, err := s.manager.GetCurrentProfileName()
	if err != nil {
		currentProfile = ""
	}

	profiles, _ := s.manager.ListProfiles()

	state := map[string]interface{}{
		"current_profile": currentProfile,
		"total_profiles":  len(profiles),
		"timestamp":       time.Now(),
		"version":         "1.0.0",
	}

	s.writeSuccess(w, "State retrieved successfully", state)
}

// handleHistory returns usage history
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	history, err := s.manager.GetHistory()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to get history: %v", err))
		return
	}

	// Limit history to last 50 entries for web interface
	if len(history) > 50 {
		history = history[:50]
	}

	s.writeSuccess(w, "History retrieved successfully", history)
}

// handleTest tests a profile configuration
func (s *Server) handleTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract profile name from URL
	name := strings.TrimPrefix(r.URL.Path, "/api/test/")
	if name == "" {
		s.writeError(w, http.StatusBadRequest, "Profile name required")
		return
	}

	// Load profile
	profile, err := s.manager.LoadProfile(name)
	if err != nil {
		s.writeError(w, http.StatusNotFound, fmt.Sprintf("Profile not found: %v", err))
		return
	}

	// Create tester and run test
	profileTester := tester.New(30 * time.Second)

	// Test connectivity
	testResult, err := profileTester.TestConnectivity(&profile.Config)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Test failed: %v", err))
		return
	}

	result := map[string]interface{}{
		"profile":     name,
		"success":     testResult.StatusCode >= 200 && testResult.StatusCode < 300,
		"status_code": testResult.StatusCode,
		"duration":    testResult.Duration.Milliseconds(),
		"message":     "Configuration test completed",
		"timestamp":   time.Now(),
	}

	s.writeSuccess(w, "Test completed", result)
}

// handleImport handles profile import
func (s *Server) handleImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Read multipart form data
	err := r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Failed to parse form: %v", err))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Failed to get file: %v", err))
		return
	}
	defer file.Close()

	// Read file content
	content, err := io.ReadAll(file)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to read file: %v", err))
		return
	}

	// Create temporary file for import
	tempFile := filepath.Join(os.TempDir(), header.Filename)
	if err := os.WriteFile(tempFile, content, 0644); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create temp file: %v", err))
		return
	}
	defer os.Remove(tempFile)

	// Use importer to import profile
	imp := importer.New()
	importedProfile, err := imp.ImportProfile(tempFile)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Failed to import profile: %v", err))
		return
	}

	// Check if profile already exists
	originalName := importedProfile.Name
	counter := 1
	for s.manager.ProfileExists(importedProfile.Name) {
		importedProfile.Name = fmt.Sprintf("%s-%d", originalName, counter)
		counter++
	}

	// Save the imported profile
	if err := s.manager.SaveProfile(importedProfile); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save imported profile: %v", err))
		return
	}

	result := map[string]interface{}{
		"filename":      header.Filename,
		"profile_name":  importedProfile.Name,
		"original_name": originalName,
		"renamed":       importedProfile.Name != originalName,
		"size":          len(content),
		"message":       "Profile imported successfully",
	}

	s.writeSuccess(w, "Import processed", result)
}

// handleExport handles profile export
func (s *Server) handleExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract profile name from URL
	name := strings.TrimPrefix(r.URL.Path, "/api/export/")
	if name == "" {
		s.writeError(w, http.StatusBadRequest, "Profile name required")
		return
	}

	// Load profile
	profile, err := s.manager.LoadProfile(name)
	if err != nil {
		s.writeError(w, http.StatusNotFound, fmt.Sprintf("Profile not found: %v", err))
		return
	}

	// Check for include_secrets query parameter
	includeSecrets := r.URL.Query().Get("include_secrets") == "true"

	// Use exporter to create export data
	exp := exporter.New()

	// Create temporary file for export
	tempFile := filepath.Join(os.TempDir(), fmt.Sprintf("%s.cxs", name))
	if err := exp.ExportProfile(profile, tempFile, includeSecrets); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to export profile: %v", err))
		return
	}
	defer os.Remove(tempFile)

	// Read the exported data to send as response
	exportData, err := os.ReadFile(tempFile)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to read export data: %v", err))
		return
	}

	// Set headers for file download
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s.cxs", name))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(exportData)))

	// Send the file
	w.Write(exportData)
}

// sanitizeConfig removes sensitive information from config
func (s *Server) sanitizeConfig(cfg config.Config) map[string]interface{} {
	result := map[string]interface{}{
		"base_url":             cfg.BaseURL,
		"model":                cfg.Model,
		"max_tokens":           cfg.MaxTokens,
		"temperature":          cfg.Temperature,
		"top_p":                cfg.TopP,
		"frequency_penalty":    cfg.FrequencyPenalty,
		"presence_penalty":     cfg.PresencePenalty,
		"system_prompt":        cfg.SystemPrompt,
		"timeout":              cfg.Timeout,
		"retry_attempts":       cfg.RetryAttempts,
		"retry_delay":          cfg.RetryDelay,
		"log_level":            cfg.LogLevel,
		"output_format":        cfg.OutputFormat,
		"enable_streaming":     cfg.EnableStreaming,
		"enable_auto_save":     cfg.EnableAutoSave,
		"workspace_settings":   cfg.WorkspaceSettings,
		"plugin_configuration": cfg.PluginConfiguration,
	}

	// Sanitize API key - show only first 8 and last 4 characters
	if cfg.APIKey != "" {
		if len(cfg.APIKey) > 12 {
			result["api_key"] = cfg.APIKey[:8] + "..." + cfg.APIKey[len(cfg.APIKey)-4:]
		} else {
			result["api_key"] = strings.Repeat("*", len(cfg.APIKey))
		}
	}

	// Sanitize custom headers
	if cfg.CustomHeaders != nil {
		sanitizedHeaders := make(map[string]string)
		for k, v := range cfg.CustomHeaders {
			// Don't show sensitive headers
			if strings.Contains(strings.ToLower(k), "auth") ||
				strings.Contains(strings.ToLower(k), "token") ||
				strings.Contains(strings.ToLower(k), "key") {
				sanitizedHeaders[k] = "[HIDDEN]"
			} else {
				sanitizedHeaders[k] = v
			}
		}
		result["custom_headers"] = sanitizedHeaders
	}

	return result
}

// parseProfileFromRequest converts request data to config.Profile
func (s *Server) parseProfileFromRequest(data map[string]interface{}) (config.Profile, error) {
	profile := config.Profile{
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Parse basic fields
	if name, ok := data["name"].(string); ok {
		profile.Name = name
	} else {
		return profile, fmt.Errorf("name is required")
	}

	if desc, ok := data["description"].(string); ok {
		profile.Description = desc
	}

	if tags, ok := data["tags"].([]interface{}); ok {
		profile.Tags = make([]string, len(tags))
		for i, tag := range tags {
			if tagStr, ok := tag.(string); ok {
				profile.Tags[i] = tagStr
			}
		}
	}

	// Parse config
	if configData, ok := data["config"].(map[string]interface{}); ok {
		profile.Config = s.parseConfig(configData)
	} else {
		// Use default config if not provided
		profile.Config = s.manager.GetEmptyConfig()
	}

	return profile, nil
}

// parseConfig converts request config data to config.Config
func (s *Server) parseConfig(data map[string]interface{}) config.Config {
	cfg := s.manager.GetEmptyConfig()

	// String fields
	if v, ok := data["api_key"].(string); ok {
		cfg.APIKey = v
	}
	if v, ok := data["base_url"].(string); ok {
		cfg.BaseURL = v
	}
	if v, ok := data["model"].(string); ok {
		cfg.Model = v
	}
	if v, ok := data["system_prompt"].(string); ok {
		cfg.SystemPrompt = v
	}
	if v, ok := data["log_level"].(string); ok {
		cfg.LogLevel = v
	}
	if v, ok := data["output_format"].(string); ok {
		cfg.OutputFormat = v
	}

	// Numeric fields
	if v, ok := data["max_tokens"].(float64); ok {
		cfg.MaxTokens = int(v)
	}
	if v, ok := data["timeout"].(float64); ok {
		cfg.Timeout = int(v)
	}
	if v, ok := data["retry_attempts"].(float64); ok {
		cfg.RetryAttempts = int(v)
	}
	if v, ok := data["retry_delay"].(float64); ok {
		cfg.RetryDelay = int(v)
	}

	// Float fields
	if v, ok := data["temperature"].(float64); ok {
		cfg.Temperature = v
	}
	if v, ok := data["top_p"].(float64); ok {
		cfg.TopP = v
	}
	if v, ok := data["frequency_penalty"].(float64); ok {
		cfg.FrequencyPenalty = v
	}
	if v, ok := data["presence_penalty"].(float64); ok {
		cfg.PresencePenalty = v
	}

	// Boolean fields
	if v, ok := data["enable_streaming"].(bool); ok {
		cfg.EnableStreaming = v
	}
	if v, ok := data["enable_auto_save"].(bool); ok {
		cfg.EnableAutoSave = v
	}

	// Map fields
	if v, ok := data["custom_headers"].(map[string]interface{}); ok {
		cfg.CustomHeaders = make(map[string]string)
		for k, val := range v {
			if strVal, ok := val.(string); ok {
				cfg.CustomHeaders[k] = strVal
			}
		}
	}

	if v, ok := data["workspace_settings"].(map[string]interface{}); ok {
		cfg.WorkspaceSettings = v
	}

	if v, ok := data["plugin_configuration"].(map[string]interface{}); ok {
		cfg.PluginConfiguration = v
	}

	return cfg
}
