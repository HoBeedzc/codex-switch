package tester

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hobee/codex-switch/internal/config"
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

	// Add custom headers if configured
	if cfg.CustomHeaders != nil {
		for key, value := range cfg.CustomHeaders {
			req.Header.Set(key, value)
		}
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

	// Add custom headers if configured
	if cfg.CustomHeaders != nil {
		for key, value := range cfg.CustomHeaders {
			req.Header.Set(key, value)
		}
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

	// Add custom headers if configured
	if cfg.CustomHeaders != nil {
		for key, value := range cfg.CustomHeaders {
			req.Header.Set(key, value)
		}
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