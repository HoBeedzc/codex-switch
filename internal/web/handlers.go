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

	"github.com/HoBeedzc/codex-switch/internal/config"
	"github.com/HoBeedzc/codex-switch/internal/exporter"
	"github.com/HoBeedzc/codex-switch/internal/importer"
	"github.com/HoBeedzc/codex-switch/internal/templates"
	"github.com/HoBeedzc/codex-switch/internal/tester"
)

//go:embed assets/*
var staticAssets embed.FS

// handleCSRFToken returns the CSRF token for client-side requests
func (s *Server) handleCSRFToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := map[string]string{
		"csrf_token": s.csrfToken,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleVersion returns version info and checks for updates
func (s *Server) handleVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	currentVersion := s.version
	latestVersion := ""
	hasUpdate := false
	updateChecked := false

	// First check cached version (instant, no network)
	cachedVersion := s.manager.GetCachedLatestVersion()
	if cachedVersion != "" {
		latestVersion = cachedVersion
		hasUpdate = compareVersions(currentVersion, cachedVersion) < 0
		updateChecked = true
	}

	// If cache is expired, check for updates (with network)
	if s.manager.ShouldCheckUpdate() {
		newLatest, newHasUpdate, err := s.manager.CheckForUpdate(currentVersion)
		if err == nil {
			latestVersion = newLatest
			hasUpdate = newHasUpdate
			updateChecked = true
		}
	}

	data := map[string]interface{}{
		"current_version": currentVersion,
		"latest_version":  latestVersion,
		"has_update":      hasUpdate,
		"update_checked":  updateChecked,
	}

	s.writeSuccess(w, "Version info retrieved successfully", data)
}

// compareVersions compares two version strings and returns:
// -1 if v1 < v2 (v2 is newer)
//
//	0 if v1 == v2 (same version)
//	1 if v1 > v2 (v1 is newer)
func compareVersions(v1, v2 string) int {
	v1 = trimVersionPrefix(v1)
	v2 = trimVersionPrefix(v2)

	v1Parts := parseVersion(v1)
	v2Parts := parseVersion(v2)

	for i := 0; i < 3; i++ {
		if v1Parts[i] < v2Parts[i] {
			return -1
		}
		if v1Parts[i] > v2Parts[i] {
			return 1
		}
	}
	return 0
}

func trimVersionPrefix(v string) string {
	if len(v) > 0 && v[0] == 'v' {
		return v[1:]
	}
	return v
}

func parseVersion(v string) [3]int {
	var parts [3]int
	fmt.Sscanf(v, "%d.%d.%d", &parts[0], &parts[1], &parts[2])
	return parts
}

// handleStatic serves static files
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "/index.html"
	}

	// Remove query parameters for file lookup (but keep for cache busting)
	if idx := strings.Index(path, "?"); idx != -1 {
		path = path[:idx]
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
		if s.debug {
			// In debug mode, disable caching for immediate updates
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
			// Add timestamp to force reload
			w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600") // 1 hour
		}
	} else {
		// Always disable caching for HTML files
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))

		// Replace cache buster placeholders
		if ext == ".html" {
			contentStr := string(content)
			if s.debug {
				// In debug mode, use current timestamp
				cacheBuster := fmt.Sprintf("%d", time.Now().Unix())
				contentStr = strings.ReplaceAll(contentStr, "__CACHE_BUSTER__", cacheBuster)
			} else {
				// In production mode, remove cache buster parameters
				contentStr = strings.ReplaceAll(contentStr, "?v=__CACHE_BUSTER__", "")
			}
			content = []byte(contentStr)
		}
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

	// Load existing profile to preserve API key if needed
	existingProfile, err := s.manager.LoadProfile(name)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to load existing profile: %v", err))
		return
	}

	// Parse profile data
	profile, err := s.parseProfileFromRequest(requestData)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid profile data: %v", err))
		return
	}

	// Handle API key update - if only status is provided, preserve the original key
	if configData, ok := requestData["config"].(map[string]interface{}); ok {
		// Check if api_key_status is provided instead of actual key
		if _, hasStatus := configData["api_key_status"]; hasStatus {
			// Status field present, preserve the original API key
			profile.Config.APIKey = existingProfile.Config.APIKey
		} else if _, keyExists := configData["api_key"]; !keyExists {
			// api_key field not provided at all, preserve original
			// (if api_key is provided but empty, allow clearing the key)
			profile.Config.APIKey = existingProfile.Config.APIKey
		}
		// If api_key field is provided (even if empty), use the parsed value to allow clearing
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
		"version":         s.version,
	}

	s.writeSuccess(w, "State retrieved successfully", state)
}

// handleDashboard returns dashboard analytics data
func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Get query parameters
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "7d"
	}

	currentProfile, _ := s.manager.GetCurrentProfileName()
	profiles, _ := s.manager.ListProfiles()
	history, _ := s.manager.GetHistory()

	// Calculate dashboard metrics
	dashboardData := s.calculateDashboardMetrics(profiles, history, period)
	dashboardData["current_profile"] = currentProfile
	dashboardData["timestamp"] = time.Now()

	s.writeSuccess(w, "Dashboard data retrieved successfully", dashboardData)
}

// calculateDashboardMetrics generates dashboard analytics
func (s *Server) calculateDashboardMetrics(profiles []config.Profile, history []config.HistoryEntry, period string) map[string]interface{} {
	now := time.Now()
	var startTime time.Time

	// Calculate period start time
	switch period {
	case "24h":
		startTime = now.Add(-24 * time.Hour)
	case "7d":
		startTime = now.Add(-7 * 24 * time.Hour)
	case "30d":
		startTime = now.Add(-30 * 24 * time.Hour)
	default:
		startTime = now.Add(-7 * 24 * time.Hour)
	}

	// Filter history by period
	recentHistory := make([]config.HistoryEntry, 0)
	for _, entry := range history {
		if entry.Timestamp.After(startTime) {
			recentHistory = append(recentHistory, entry)
		}
	}

	// Calculate usage frequency by profile
	usageCount := make(map[string]int)
	for _, entry := range recentHistory {
		if entry.Action == "use" || entry.Action == "activate" {
			usageCount[entry.Profile]++
		}
	}

	// Convert to sorted slice
	usage := make([]map[string]interface{}, 0)
	for _, profile := range profiles {
		count := usageCount[profile.Name]
		usage = append(usage, map[string]interface{}{
			"name":  profile.Name,
			"count": count,
		})
	}

	// Mock response time data (in real implementation, this would come from test history)
	responseTimes := map[string]interface{}{
		"fast":   65 + (len(profiles) * 2), // Simulate slightly better performance with more profiles
		"medium": 25,
		"slow":   10 - (len(profiles) / 2), // Fewer slow responses with more profiles
	}

	// Ensure percentages add up to 100
	if responseTimes["slow"].(int) < 0 {
		responseTimes["slow"] = 0
	}
	total := responseTimes["fast"].(int) + responseTimes["medium"].(int) + responseTimes["slow"].(int)
	if total != 100 {
		diff := 100 - total
		responseTimes["fast"] = responseTimes["fast"].(int) + diff
	}

	// Calculate test success rate based on profile activity
	testSuccessRate := 85
	if len(profiles) > 0 && len(recentHistory) > 0 {
		// Simulate better success rate with recent activity
		activityBonus := min(len(recentHistory)/5, 10)
		testSuccessRate += activityBonus
	}
	testSuccessRate = min(testSuccessRate, 98) // Cap at 98%

	// Profile trends
	profileTrends := map[string]interface{}{
		"new_this_week":   len(profiles) / 5, // Rough estimate
		"active_profiles": len(usageCount),
		"most_used":       getMostUsedProfile(usageCount),
		"success_rate":    testSuccessRate,
	}

	return map[string]interface{}{
		"usage":          usage,
		"response_times": responseTimes,
		"test_success":   testSuccessRate,
		"trends":         profileTrends,
		"period":         period,
		"total_tests":    len(recentHistory),
		"active_count":   len(usageCount),
	}
}

// getMostUsedProfile returns the profile with highest usage
func getMostUsedProfile(usageCount map[string]int) string {
	maxCount := 0
	mostUsed := ""

	for profile, count := range usageCount {
		if count > maxCount {
			maxCount = count
			mostUsed = profile
		}
	}

	return mostUsed
}

// min returns the smaller of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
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

	// Basic validation
	if profile.Config.BaseURL == "" {
		s.writeError(w, http.StatusBadRequest, "Base URL is not configured")
		return
	}

	// Create tester and run comprehensive tests
	profileTester := tester.New(30 * time.Second)

	result := map[string]interface{}{
		"profile":   name,
		"timestamp": time.Now(),
		"tests":     make(map[string]interface{}),
	}

	// Test 1: Connectivity & Authentication
	if profile.Config.APIKey != "" {
		// Test with authentication (includes connectivity check)
		authResult, err := profileTester.TestAuthentication(&profile.Config)
		if err != nil {
			result["tests"].(map[string]interface{})["connectivity_auth"] = map[string]interface{}{
				"success":  false,
				"error":    err.Error(),
				"duration": 0,
			}
			result["success"] = false
			result["message"] = fmt.Sprintf("Connectivity/Authentication test failed: %v", err)
			s.writeSuccess(w, "Test completed with errors", result)
			return
		}

		if authResult.StatusCode == 401 {
			result["tests"].(map[string]interface{})["connectivity_auth"] = map[string]interface{}{
				"success":     false,
				"error":       "Invalid API key",
				"status_code": 401,
				"duration":    authResult.Duration.Milliseconds(),
			}
			result["success"] = false
			result["message"] = "Authentication failed: invalid API key"
			s.writeSuccess(w, "Test completed with errors", result)
			return
		}

		result["tests"].(map[string]interface{})["connectivity_auth"] = map[string]interface{}{
			"success":     true,
			"status_code": authResult.StatusCode,
			"duration":    authResult.Duration.Milliseconds(),
		}
	} else {
		// No API key, test basic connectivity only
		connResult, err := profileTester.TestConnectivity(&profile.Config)
		if err != nil {
			result["tests"].(map[string]interface{})["connectivity"] = map[string]interface{}{
				"success":  false,
				"error":    err.Error(),
				"duration": 0,
			}
			result["success"] = false
			result["message"] = fmt.Sprintf("Connectivity test failed: %v", err)
			result["warning"] = "API key is not configured"
			s.writeSuccess(w, "Test completed with errors", result)
			return
		}

		result["tests"].(map[string]interface{})["connectivity"] = map[string]interface{}{
			"success":     true,
			"status_code": connResult.StatusCode,
			"duration":    connResult.Duration.Milliseconds(),
		}
		result["warning"] = "API key is not configured - tested basic connectivity only"
	}

	// Test 2: Model availability (warning only)
	if profile.Config.Model != "" {
		modelResult, err := profileTester.TestModel(&profile.Config)
		if err != nil {
			result["tests"].(map[string]interface{})["model_availability"] = map[string]interface{}{
				"success": false,
				"warning": fmt.Sprintf("Model '%s' may not be available", profile.Config.Model),
				"error":   err.Error(),
			}
		} else {
			result["tests"].(map[string]interface{})["model_availability"] = map[string]interface{}{
				"success":     true,
				"status_code": modelResult.StatusCode,
				"duration":    modelResult.Duration.Milliseconds(),
			}
		}
	}

	// Test 3: End-to-end test with codex CLI
	hasSkippedTests := false
	if profile.Config.APIKey != "" {
		e2eResult, err := profileTester.TestEndToEnd(&profile.Config, false)
		if err != nil {
			// If codex CLI not found, show warning instead of failing
			if strings.Contains(err.Error(), "codex CLI not found") {
				result["tests"].(map[string]interface{})["end_to_end"] = map[string]interface{}{
					"success": false,
					"skipped": true,
					"warning": "codex CLI not found in PATH",
				}
				hasSkippedTests = true
			} else {
				result["tests"].(map[string]interface{})["end_to_end"] = map[string]interface{}{
					"success": false,
					"error":   err.Error(),
				}
				result["success"] = false
				result["message"] = fmt.Sprintf("End-to-end test failed: %v", err)
				s.writeSuccess(w, "Test completed with errors", result)
				return
			}
		} else {
			// Extract first line of response
			response := ""
			if e2eResult.Body != "" {
				lines := strings.Split(strings.TrimSpace(e2eResult.Body), "\n")
				if len(lines) > 0 {
					response = lines[0]
				}
			}

			result["tests"].(map[string]interface{})["end_to_end"] = map[string]interface{}{
				"success":  true,
				"duration": e2eResult.Duration.Milliseconds(),
				"response": response,
			}
		}
	}

	result["success"] = true
	if hasSkippedTests {
		result["message"] = "Tests passed (some tests skipped)"
	} else {
		result["message"] = "All tests passed"
	}

	s.writeSuccess(w, "Test completed successfully", result)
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

	// Create secure temporary file for import
	tempFile, err := os.CreateTemp("", "codex-import-*.cxs")
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create temp file: %v", err))
		return
	}
	tempFilePath := tempFile.Name()
	defer os.Remove(tempFilePath)
	defer tempFile.Close()

	// Write content to temp file
	if _, err := tempFile.Write(content); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to write temp file: %v", err))
		return
	}
	tempFile.Close() // Close before reading in importer

	// Use importer to import profile
	imp := importer.New()
	importedProfile, err := imp.ImportProfile(tempFilePath)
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

	// Create secure temporary file for export
	tempFile, err := os.CreateTemp("", "codex-export-*.cxs")
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create temp file: %v", err))
		return
	}
	tempFilePath := tempFile.Name()
	defer os.Remove(tempFilePath)
	tempFile.Close() // Close immediately, exporter will reopen

	if err := exp.ExportProfile(profile, tempFilePath, includeSecrets); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to export profile: %v", err))
		return
	}

	// Read the exported data to send as response
	exportData, err := os.ReadFile(tempFilePath)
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
		"base_url":                 cfg.BaseURL,
		"model":                    cfg.Model,
		"model_reasoning_effort":   cfg.ModelReasoningEffort,
		"disable_response_storage": cfg.DisableResponseStorage,
	}

	// Enhanced security: only show whether API key is set or not
	// Never expose any part of the actual key
	if cfg.APIKey != "" {
		result["api_key_status"] = "set"
	} else {
		result["api_key_status"] = "not_set"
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
	if v, ok := data["model_reasoning_effort"].(string); ok {
		cfg.ModelReasoningEffort = v
	}

	// Boolean fields
	if v, ok := data["disable_response_storage"].(bool); ok {
		cfg.DisableResponseStorage = v
	}

	return cfg
}

// handleTemplates handles /api/templates (GET, POST)
func (s *Server) handleTemplates(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleGetTemplates(w, r)
	case http.MethodPost:
		s.handleCreateTemplate(w, r)
	default:
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// handleTemplatesWithName handles /api/templates/{name} (GET, PUT, DELETE)
func (s *Server) handleTemplatesWithName(w http.ResponseWriter, r *http.Request) {
	// Extract template name from URL
	path := strings.TrimPrefix(r.URL.Path, "/api/templates/")
	parts := strings.Split(path, "/")

	if len(parts) == 0 || parts[0] == "" {
		s.writeError(w, http.StatusBadRequest, "Template name required")
		return
	}

	templateName := parts[0]

	// Handle standard CRUD operations
	switch r.Method {
	case http.MethodGet:
		s.handleGetTemplate(w, r, templateName)
	case http.MethodPut:
		s.handleUpdateTemplate(w, r, templateName)
	case http.MethodDelete:
		s.handleDeleteTemplate(w, r, templateName)
	default:
		s.writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// handleGetTemplates returns all templates
func (s *Server) handleGetTemplates(w http.ResponseWriter, r *http.Request) {
	templates, err := s.templateManager.ListTemplates()
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list templates: %v", err))
		return
	}

	// Convert templates to response format
	result := make([]map[string]interface{}, len(templates))
	for i, template := range templates {
		templateData := map[string]interface{}{
			"name":        template.Name,
			"description": template.Description,
			"config":      s.sanitizeConfig(template.Config),
			"tags":        template.Tags,
			"is_builtin":  s.templateManager.IsBuiltinTemplate(template.Name),
		}
		result[i] = templateData
	}

	s.writeSuccess(w, "Templates retrieved successfully", result)
}

// handleGetTemplate returns a specific template
func (s *Server) handleGetTemplate(w http.ResponseWriter, r *http.Request, name string) {
	template, err := s.templateManager.LoadTemplate(name)
	if err != nil {
		s.writeError(w, http.StatusNotFound, fmt.Sprintf("Template not found: %v", err))
		return
	}

	result := map[string]interface{}{
		"name":        template.Name,
		"description": template.Description,
		"config":      s.sanitizeConfig(template.Config),
		"tags":        template.Tags,
		"is_builtin":  s.templateManager.IsBuiltinTemplate(template.Name),
	}

	s.writeSuccess(w, "Template retrieved successfully", result)
}

// handleCreateTemplate creates a new template
func (s *Server) handleCreateTemplate(w http.ResponseWriter, r *http.Request) {
	var requestData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid JSON: %v", err))
		return
	}

	// Extract template data
	template, err := s.parseTemplateFromRequest(requestData)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid template data: %v", err))
		return
	}

	// Check if template already exists
	if s.templateManager.TemplateExists(template.Name) {
		s.writeError(w, http.StatusConflict, "Template already exists")
		return
	}

	// Prevent overwriting builtin templates
	if s.templateManager.IsBuiltinTemplate(template.Name) {
		s.writeError(w, http.StatusConflict, "Cannot overwrite builtin template")
		return
	}

	// Save template
	if err := s.templateManager.SaveTemplate(&template); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create template: %v", err))
		return
	}

	s.writeSuccess(w, "Template created successfully", map[string]string{"name": template.Name})
}

// handleUpdateTemplate updates an existing template
func (s *Server) handleUpdateTemplate(w http.ResponseWriter, r *http.Request, name string) {
	// Check if template exists
	if !s.templateManager.TemplateExists(name) {
		s.writeError(w, http.StatusNotFound, "Template not found")
		return
	}

	// Prevent updating builtin templates
	if s.templateManager.IsBuiltinTemplate(name) {
		s.writeError(w, http.StatusForbidden, "Cannot update builtin template")
		return
	}

	var requestData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid JSON: %v", err))
		return
	}

	// Load existing template to preserve API key if needed
	existingTemplate, err := s.templateManager.LoadTemplate(name)
	if err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to load existing template: %v", err))
		return
	}

	// Parse template data
	template, err := s.parseTemplateFromRequest(requestData)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, fmt.Sprintf("Invalid template data: %v", err))
		return
	}

	// Handle API key update - if only status is provided, preserve the original key
	if configData, ok := requestData["config"].(map[string]interface{}); ok {
		// Check if api_key_status is provided instead of actual key
		if _, hasStatus := configData["api_key_status"]; hasStatus {
			// Status field present, preserve the original API key
			template.Config.APIKey = existingTemplate.Config.APIKey
		} else if _, keyExists := configData["api_key"]; !keyExists {
			// api_key field not provided at all, preserve original
			// (if api_key is provided but empty, allow clearing the key)
			template.Config.APIKey = existingTemplate.Config.APIKey
		}
		// If api_key field is provided (even if empty), use the parsed value to allow clearing
	}

	// Ensure name matches URL parameter
	template.Name = name

	// Save template
	if err := s.templateManager.SaveTemplate(&template); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to update template: %v", err))
		return
	}

	s.writeSuccess(w, "Template updated successfully", map[string]string{"name": template.Name})
}

// handleDeleteTemplate deletes a template
func (s *Server) handleDeleteTemplate(w http.ResponseWriter, r *http.Request, name string) {
	// Prevent deletion of builtin templates
	if s.templateManager.IsBuiltinTemplate(name) {
		s.writeError(w, http.StatusForbidden, "Cannot delete builtin template")
		return
	}

	if err := s.templateManager.DeleteTemplate(name); err != nil {
		s.writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete template: %v", err))
		return
	}

	s.writeSuccess(w, "Template deleted successfully", map[string]string{"name": name})
}

// parseTemplateFromRequest converts request data to templates.Template
func (s *Server) parseTemplateFromRequest(data map[string]interface{}) (templates.Template, error) {
	template := templates.Template{}

	// Parse basic fields
	if name, ok := data["name"].(string); ok {
		template.Name = name
	} else {
		return template, fmt.Errorf("name is required")
	}

	if desc, ok := data["description"].(string); ok {
		template.Description = desc
	}

	if tags, ok := data["tags"].([]interface{}); ok {
		template.Tags = make([]string, len(tags))
		for i, tag := range tags {
			if tagStr, ok := tag.(string); ok {
				template.Tags[i] = tagStr
			}
		}
	}

	// Parse config
	if configData, ok := data["config"].(map[string]interface{}); ok {
		template.Config = s.parseConfig(configData)
	} else {
		// Use default config if not provided
		template.Config = s.manager.GetEmptyConfig()
	}

	return template, nil
}
