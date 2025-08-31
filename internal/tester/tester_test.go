package tester

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hobee/codex-switch/internal/config"
)

func TestNew(t *testing.T) {
	timeout := 10 * time.Second
	tester := New(timeout)

	if tester == nil {
		t.Fatal("Expected tester to be created, got nil")
	}

	if tester.timeout != timeout {
		t.Errorf("Expected timeout %v, got %v", timeout, tester.timeout)
	}

	if tester.client.Timeout != timeout {
		t.Errorf("Expected client timeout %v, got %v", timeout, tester.client.Timeout)
	}
}

func TestTestConnectivity(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "HEAD" {
			t.Errorf("Expected HEAD request, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
	}

	tester := New(5 * time.Second)
	result, err := tester.TestConnectivity(cfg)

	if err != nil {
		t.Fatalf("Connectivity test failed: %v", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", result.StatusCode)
	}

	if result.Duration <= 0 {
		t.Error("Expected positive duration")
	}
}

func TestTestConnectivityWithCustomHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check custom headers
		if r.Header.Get("X-Custom-Header") != "test-value" {
			t.Errorf("Expected custom header, got %s", r.Header.Get("X-Custom-Header"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
		CustomHeaders: map[string]string{
			"X-Custom-Header": "test-value",
		},
	}

	tester := New(5 * time.Second)
	_, err := tester.TestConnectivity(cfg)

	if err != nil {
		t.Fatalf("Connectivity test with custom headers failed: %v", err)
	}
}

func TestTestConnectivityNoBaseURL(t *testing.T) {
	cfg := &config.Config{}

	tester := New(5 * time.Second)
	_, err := tester.TestConnectivity(cfg)

	if err == nil {
		t.Error("Expected connectivity test to fail without BaseURL")
	}

	if !strings.Contains(err.Error(), "base URL is not configured") {
		t.Errorf("Expected error about base URL, got: %v", err)
	}
}

func TestTestConnectivityServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
	}

	tester := New(5 * time.Second)
	result, err := tester.TestConnectivity(cfg)

	if err == nil {
		t.Error("Expected connectivity test to fail with server error")
	}

	if result.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", result.StatusCode)
	}
}

func TestTestConnectivityAcceptsVariousStatusCodes(t *testing.T) {
	// Test that connectivity test accepts various non-5xx status codes
	testCodes := []int{
		http.StatusOK,           // 200
		http.StatusFound,        // 302
		http.StatusNotFound,     // 404
		http.StatusUnauthorized, // 401
	}

	for _, statusCode := range testCodes {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(statusCode)
		}))

		cfg := &config.Config{
			BaseURL: server.URL,
		}

		tester := New(5 * time.Second)
		result, err := tester.TestConnectivity(cfg)

		if err != nil {
			t.Errorf("Connectivity test failed for status %d: %v", statusCode, err)
		}

		if result.StatusCode != statusCode {
			t.Errorf("Expected status %d, got %d", statusCode, result.StatusCode)
		}

		server.Close()
	}
}

func TestTestAuthentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			t.Errorf("Expected path /models, got %s", r.URL.Path)
		}

		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			t.Errorf("Expected Bearer authorization, got %s", authHeader)
		}

		if authHeader != "Bearer test-api-key" {
			t.Errorf("Expected API key 'test-api-key', got %s", strings.TrimPrefix(authHeader, "Bearer "))
		}

		contentType := r.Header.Get("Content-Type")
		if contentType != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", contentType)
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
		APIKey:  "test-api-key",
	}

	tester := New(5 * time.Second)
	result, err := tester.TestAuthentication(cfg)

	if err != nil {
		t.Fatalf("Authentication test failed: %v", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", result.StatusCode)
	}
}

func TestTestAuthenticationWithCustomHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Custom-Auth") != "custom-value" {
			t.Errorf("Expected custom auth header, got %s", r.Header.Get("X-Custom-Auth"))
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
		APIKey:  "test-key",
		CustomHeaders: map[string]string{
			"X-Custom-Auth": "custom-value",
		},
	}

	tester := New(5 * time.Second)
	_, err := tester.TestAuthentication(cfg)

	if err != nil {
		t.Fatalf("Authentication test with custom headers failed: %v", err)
	}
}

func TestTestAuthenticationNoBaseURL(t *testing.T) {
	cfg := &config.Config{
		APIKey: "test-key",
	}

	tester := New(5 * time.Second)
	_, err := tester.TestAuthentication(cfg)

	if err == nil {
		t.Error("Expected authentication test to fail without BaseURL")
	}
}

func TestTestAuthenticationNoAPIKey(t *testing.T) {
	cfg := &config.Config{
		BaseURL: "https://api.example.com",
	}

	tester := New(5 * time.Second)
	_, err := tester.TestAuthentication(cfg)

	if err == nil {
		t.Error("Expected authentication test to fail without API key")
	}

	if !strings.Contains(err.Error(), "API key is not configured") {
		t.Errorf("Expected error about API key, got: %v", err)
	}
}

func TestTestAuthenticationBaseURLWithTrailingSlash(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			t.Errorf("Expected path /models, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL + "/", // trailing slash
		APIKey:  "test-key",
	}

	tester := New(5 * time.Second)
	_, err := tester.TestAuthentication(cfg)

	if err != nil {
		t.Fatalf("Authentication test failed with trailing slash: %v", err)
	}
}

func TestTestModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expectedPath := "/models/gpt-4"
		if r.URL.Path != expectedPath {
			t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
		}

		if r.Method != "GET" {
			t.Errorf("Expected GET request, got %s", r.Method)
		}

		authHeader := r.Header.Get("Authorization")
		if authHeader != "Bearer test-api-key" {
			t.Errorf("Expected Authorization header, got %s", authHeader)
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
		Model:   "gpt-4",
		APIKey:  "test-api-key",
	}

	tester := New(5 * time.Second)
	result, err := tester.TestModel(cfg)

	if err != nil {
		t.Fatalf("Model test failed: %v", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", result.StatusCode)
	}
}

func TestTestModelNotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
		Model:   "nonexistent-model",
		APIKey:  "test-key",
	}

	tester := New(5 * time.Second)
	result, err := tester.TestModel(cfg)

	// 404 is considered a valid response for model testing
	if err != nil {
		t.Fatalf("Model test should not fail with 404: %v", err)
	}

	if result.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", result.StatusCode)
	}
}

func TestTestModelUnauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
		Model:   "gpt-4",
		APIKey:  "invalid-key",
	}

	tester := New(5 * time.Second)
	result, err := tester.TestModel(cfg)

	if err == nil {
		t.Error("Expected model test to fail with 401")
	}

	if result.StatusCode != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", result.StatusCode)
	}

	if !strings.Contains(err.Error(), "authentication failed") {
		t.Errorf("Expected authentication failure error, got: %v", err)
	}
}

func TestTestModelNoBaseURL(t *testing.T) {
	cfg := &config.Config{
		Model: "gpt-4",
	}

	tester := New(5 * time.Second)
	_, err := tester.TestModel(cfg)

	if err == nil {
		t.Error("Expected model test to fail without BaseURL")
	}
}

func TestTestModelNoModel(t *testing.T) {
	cfg := &config.Config{
		BaseURL: "https://api.example.com",
	}

	tester := New(5 * time.Second)
	_, err := tester.TestModel(cfg)

	if err == nil {
		t.Error("Expected model test to fail without model")
	}

	if !strings.Contains(err.Error(), "model is not configured") {
		t.Errorf("Expected error about model, got: %v", err)
	}
}

func TestTestModelWithoutAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Should not have Authorization header
		if authHeader := r.Header.Get("Authorization"); authHeader != "" {
			t.Errorf("Expected no Authorization header, got %s", authHeader)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
		Model:   "gpt-4",
		// No API key
	}

	tester := New(5 * time.Second)
	result, err := tester.TestModel(cfg)

	if err != nil {
		t.Fatalf("Model test should work without API key: %v", err)
	}

	if result.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", result.StatusCode)
	}
}

func TestTestModelUnexpectedStatusCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	cfg := &config.Config{
		BaseURL: server.URL,
		Model:   "gpt-4",
		APIKey:  "test-key",
	}

	tester := New(5 * time.Second)
	result, err := tester.TestModel(cfg)

	if err == nil {
		t.Error("Expected model test to fail with 500")
	}

	if result.StatusCode != http.StatusInternalServerError {
		t.Errorf("Expected status 500, got %d", result.StatusCode)
	}

	if !strings.Contains(err.Error(), "unexpected status code: 500") {
		t.Errorf("Expected unexpected status code error, got: %v", err)
	}
}
