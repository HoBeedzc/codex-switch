# Makefile for codex-switch

BINARY_NAME=codex-switch
VERSION?=$(shell git describe --tags --always 2>/dev/null || echo "dev")
BUILD_DIR=dist
LDFLAGS=-ldflags="-s -w -X main.version=$(VERSION)"

.PHONY: all build clean test install uninstall dev fmt lint vet deps help

all: build ## Build the application

build: ## Build for current platform
	@echo "Building $(BINARY_NAME) v$(VERSION)..."
	go build $(LDFLAGS) -o $(BINARY_NAME) .

build-all: ## Build for all platforms
	@echo "Building for all platforms..."
	@chmod +x scripts/build.sh
	./scripts/build.sh

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f $(BINARY_NAME)

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

test-coverage: ## Run tests with coverage
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

install: build ## Install binary to GOPATH/bin
	@echo "Installing $(BINARY_NAME)..."
	go install $(LDFLAGS) .

uninstall: ## Remove binary from GOPATH/bin
	@echo "Uninstalling $(BINARY_NAME)..."
	rm -f $(GOPATH)/bin/$(BINARY_NAME)

dev: ## Run in development mode
	@echo "Running in development mode..."
	go run . --help

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...

lint: ## Run linter
	@echo "Running linter..."
	golangci-lint run

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

npm-pack: ## Create npm package
	@echo "Creating npm package..."
	npm pack

release: clean build-all ## Prepare release
	@echo "Release artifacts ready in $(BUILD_DIR)/"

init-dev: ## Initialize development environment
	@echo "Initializing development environment..."
	go mod download
	@if command -v golangci-lint >/dev/null 2>&1; then \
		echo "golangci-lint already installed"; \
	else \
		echo "Installing golangci-lint..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)