package tester

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/HoBeedzc/codex-switch/internal/config"
)

type TestResult struct {
	StatusCode int
	Headers    http.Header
	Body       string
	Duration   time.Duration
}

type Tester struct {
	client  *http.Client
	timeout time.Duration
}

func New(timeout time.Duration) *Tester {
	return &Tester{
		client: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

func (t *Tester) TestConnectivity(cfg *config.Config) (*TestResult, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("base URL is not configured")
	}

	// Try a simple HEAD request to test connectivity
	req, err := http.NewRequest("HEAD", cfg.BaseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	start := time.Now()
	resp, err := t.client.Do(req)
	duration := time.Since(start)

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	result := &TestResult{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Duration:   duration,
	}

	// Accept various success codes for connectivity test
	if resp.StatusCode >= 200 && resp.StatusCode < 500 {
		return result, nil
	}

	return result, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
}

func (t *Tester) TestAuthentication(cfg *config.Config) (*TestResult, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("base URL is not configured")
	}

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API key is not configured")
	}

	// Try an authenticated endpoint
	authURL := strings.TrimSuffix(cfg.BaseURL, "/") + "/models"

	req, err := http.NewRequest("GET", authURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authorization header
	req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := t.client.Do(req)
	duration := time.Since(start)

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	result := &TestResult{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Duration:   duration,
	}

	return result, nil
}

func (t *Tester) TestModel(cfg *config.Config) (*TestResult, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("base URL is not configured")
	}

	if cfg.Model == "" {
		return nil, fmt.Errorf("model is not configured")
	}

	// Try to check if the model is available
	modelURL := strings.TrimSuffix(cfg.BaseURL, "/") + "/models/" + cfg.Model

	req, err := http.NewRequest("GET", modelURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add authorization header if API key is available
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}

	req.Header.Set("Content-Type", "application/json")

	start := time.Now()
	resp, err := t.client.Do(req)
	duration := time.Since(start)

	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	result := &TestResult{
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		Duration:   duration,
	}

	// For model testing, we expect 200 or 404 as valid responses
	// 404 means the model doesn't exist, which is useful information
	if resp.StatusCode == 200 || resp.StatusCode == 404 {
		return result, nil
	}

	// If we get 401, it means auth failed
	if resp.StatusCode == 401 {
		return result, fmt.Errorf("authentication failed")
	}

	return result, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
}

// TestEndToEnd tests the configuration by executing a real codex command
// This temporarily applies the configuration and runs `codex exec "hi"`
func (t *Tester) TestEndToEnd(cfg *config.Config, verbose bool) (*TestResult, error) {
	if cfg.BaseURL == "" {
		return nil, fmt.Errorf("base URL is not configured")
	}

	if cfg.APIKey == "" {
		return nil, fmt.Errorf("API key is not configured")
	}

	// Create a temporary configuration applier to apply test config
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	codexDir := filepath.Join(homeDir, ".codex")
	authPath := filepath.Join(codexDir, "auth.json")
	configPath := filepath.Join(codexDir, "config.toml")

	// Check if files existed before testing and capture their permissions
	// We use !os.IsNotExist() to be safe: if stat fails for any reason other than
	// "file not found" (e.g., permission denied), we treat the file as existing.
	// This prevents accidentally deleting files we couldn't read.
	authStat, authStatErr := os.Stat(authPath)
	authExistedBefore := !os.IsNotExist(authStatErr)
	var authOriginalMode os.FileMode
	if authStatErr == nil {
		authOriginalMode = authStat.Mode()
	} else if authExistedBefore {
		// File exists but we can't stat it (e.g., permission denied) - refuse to proceed
		return nil, fmt.Errorf("cannot stat %s (refusing to proceed to protect user data): %w", authPath, authStatErr)
	}

	configStat, configStatErr := os.Stat(configPath)
	configExistedBefore := !os.IsNotExist(configStatErr)
	var configOriginalMode os.FileMode
	if configStatErr == nil {
		configOriginalMode = configStat.Mode()
	} else if configExistedBefore {
		// File exists but we can't stat it (e.g., permission denied) - refuse to proceed
		return nil, fmt.Errorf("cannot stat %s (refusing to proceed to protect user data): %w", configPath, configStatErr)
	}

	// Backup current configuration (only if files exist)
	// We MUST successfully backup existing files before proceeding,
	// otherwise we risk permanently losing user configuration
	var authBackup, configBackup []byte
	if authExistedBefore {
		var err error
		authBackup, err = os.ReadFile(authPath)
		if err != nil {
			return nil, fmt.Errorf("failed to backup existing auth.json (refusing to proceed to protect user data): %w", err)
		}
	}
	if configExistedBefore {
		var err error
		configBackup, err = os.ReadFile(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to backup existing config.toml (refusing to proceed to protect user data): %w", err)
		}
	}

	// Ensure we restore configuration no matter what
	defer func() {
		if authExistedBefore {
			// File existed before - restore it with original permissions
			if authBackup != nil {
				os.WriteFile(authPath, authBackup, authOriginalMode)
			}
		} else {
			// File didn't exist before - delete it if it was created
			os.Remove(authPath)
		}

		if configExistedBefore {
			// File existed before - restore it with original permissions
			if configBackup != nil {
				os.WriteFile(configPath, configBackup, configOriginalMode)
			}
		} else {
			// File didn't exist before - delete it if it was created
			os.Remove(configPath)
		}
	}()

	// Apply test configuration
	if err := applyTestConfig(codexDir, cfg); err != nil {
		return nil, fmt.Errorf("failed to apply test config: %w", err)
	}

	// Execute codex exec "hi"
	cmd := exec.Command("codex", "exec", "hi")

	if verbose {
		fmt.Printf("\n    Command: codex exec \"hi\"\n")
		fmt.Printf("    Using test config: api_key=***, base_url=%s, model=%s\n", cfg.BaseURL, cfg.Model)
	}

	// Capture output
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Execute command
	start := time.Now()
	err = cmd.Run()
	duration := time.Since(start)

	result := &TestResult{
		Duration: duration,
		Body:     stdout.String(),
	}

	if err != nil {
		// Check if codex command not found
		if strings.Contains(err.Error(), "executable file not found") {
			return result, fmt.Errorf("codex CLI not found in PATH")
		}

		stderrStr := stderr.String()
		// Check for common error patterns
		if strings.Contains(stderrStr, "authentication") || strings.Contains(stderrStr, "unauthorized") {
			return result, fmt.Errorf("authentication failed")
		}
		if strings.Contains(stderrStr, "connection") || strings.Contains(stderrStr, "network") {
			return result, fmt.Errorf("connection failed: %s", stderrStr)
		}

		return result, fmt.Errorf("command failed: %w (stderr: %s)", err, stderrStr)
	}

	return result, nil
}

// applyTestConfig temporarily applies test configuration to codex files
func applyTestConfig(codexDir string, cfg *config.Config) error {
	// Ensure .codex directory exists
	if err := os.MkdirAll(codexDir, 0700); err != nil {
		return fmt.Errorf("failed to create .codex directory: %w", err)
	}

	// Write auth.json
	authData := map[string]string{
		"OPENAI_API_KEY": cfg.APIKey,
	}
	authBytes, err := json.MarshalIndent(authData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal auth.json: %w", err)
	}

	authPath := filepath.Join(codexDir, "auth.json")
	if err := os.WriteFile(authPath, authBytes, 0600); err != nil {
		return fmt.Errorf("failed to write auth.json: %w", err)
	}

	// Write config.toml
	model := cfg.Model
	if model == "" {
		model = "gpt-4"
	}

	reasoningEffort := cfg.ModelReasoningEffort
	if reasoningEffort == "" {
		reasoningEffort = "medium"
	}

	tomlContent := fmt.Sprintf(`model_provider = "test-profile"
model = %q
model_reasoning_effort = %q
disable_response_storage = %t
requires_openai_auth = %t

[model_providers]
  [model_providers.test-profile]
    name = "test-profile"
    base_url = %q
    wire_api = "responses"
    env_key = "OPENAI_API_KEY"
`,
		model,
		reasoningEffort,
		cfg.DisableResponseStorage,
		cfg.RequiresOpenAIAuth,
		cfg.BaseURL,
	)

	configPath := filepath.Join(codexDir, "config.toml")
	if err := os.WriteFile(configPath, []byte(tomlContent), 0644); err != nil {
		return fmt.Errorf("failed to write config.toml: %w", err)
	}

	return nil
}
