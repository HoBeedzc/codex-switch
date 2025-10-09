# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Codex Switch is a CLI tool written in Go for managing multiple Codex/OpenAI configuration profiles. It allows developers to switch between different AI coding environments with different API keys, models, and parameters. The project includes both Go backend logic and npm packaging for cross-platform distribution.

The project features a modern web interface with embedded frontend assets, providing both CLI and visual management capabilities. It includes comprehensive documentation in both English (README.md) and Chinese (README.zh.md).

## Development Commands

### Building the Project
```bash
# Build for current platform
go build -o codex-switch .

# Build for all platforms (uses npm script)
npm run build

# Clean build artifacts
npm run clean

# Validate code formatting
npm run validate

# Development build and run
npm run dev
```

### Running the Web Interface
```bash
# Start web interface on default port 13500
codex-switch web

# Start on custom port  
codex-switch web --port 9090

# Start on custom host (for network access)
codex-switch web --host 0.0.0.0 --port 8080

# Don't open browser automatically
codex-switch web --no-browser

# Enable debug mode (disables caching, verbose logging)
codex-switch web --debug

# Quiet mode (suppress startup messages)
codex-switch web --quiet
```

**Web Interface Features:**
- Modern pixel-themed dashboard with dark/light theme toggle
- Full profile management (create, edit, delete, activate, test)
- Template management with builtin template protection
- Drag-and-drop profile import/export functionality
- Real-time configuration testing and validation
- CSRF protection and CORS security
- Embedded static assets with cache busting in debug mode

### Testing
```bash
# Run all Go tests
go test ./...

# Run all tests via npm
npm test

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Test specific packages
go test -v ./internal/config
go test -v ./internal/exporter
go test -v ./internal/importer
go test -v ./internal/tester
```

### Installing and Running
```bash
# Install globally via npm
npm install -g .

# Run locally during development
go run . [command]

# Example commands
go run . list --verbose
go run . test my-profile
go run . current --verbose
go run . use my-profile
```

## Architecture

### Core Components

**CLI Commands (`cmd/`)**: Each command is implemented as a separate file using the Cobra CLI framework:
- `root.go` - Main command definition and version info
- `list.go` - Profile listing functionality 
- `new.go` - Profile creation with templates and interactive prompts
- `use.go` - Profile switching with real configuration file updates
- `current.go` - Show currently active profile information
- `view.go` - Profile viewing and configuration display
- `edit.go` - Profile editing with external editor integration
- `cp.go`, `mv.go`, `rm.go` - Profile management operations with template support
- `import.go`, `export.go` - Import/export functionality for sharing profiles
- `test.go` - Configuration testing and API connectivity validation
- `init.go` - Initial setup and directory structure creation
- `web.go` - Web interface for visual profile management

**Internal Packages (`internal/`)**:
- **config**: Core configuration management, profile CRUD operations, and real configuration switching
- **templates**: Built-in template system with default template and support for custom template creation, copying, and renaming
- **exporter**: Export profiles to `.cxs` files with optional secret exclusion
- **importer**: Import profiles from exported files with conflict resolution
- **tester**: API connectivity testing and configuration validation
- **ui**: Terminal UI utilities including colors and interactive prompts
- **web**: HTTP server with embedded frontend for visual profile management
  - `server.go` - Core HTTP server with CSRF protection and CORS security
  - `handlers.go` - RESTful API endpoints for profiles, templates, state, and file operations
  - `assets/` - Embedded frontend assets (HTML, CSS, JS) with cache busting support

### Configuration Management

The application manages configurations in `~/.codex-switch/` with this structure:
- `profiles/` - Individual profile configurations as YAML files
- `templates/` - Built-in and custom templates
- `state.yaml` - Current active profile tracking
- `config.yaml` - Global application settings
- `history.yaml` - Command and usage history

### Real Configuration Integration

When switching profiles, the tool updates actual Codex configuration files:
- `~/.codex/auth.json` - API credentials
- `~/.codex/config.toml` - Model settings and parameters

### Key Design Patterns

**Cobra CLI Framework**: All commands follow Cobra patterns with consistent flag handling and error management.

**YAML Configuration**: Uses `gopkg.in/yaml.v3` for all configuration serialization with struct tags for proper marshaling.

**Interactive Prompts**: Uses `github.com/manifoldco/promptui` for user-friendly interactive configuration creation and selection.

**Cross-Platform Builds**: Build script supports multiple platforms (Darwin/Linux/Windows on AMD64/ARM64) with appropriate binary naming.

**Embedded Assets**: The web interface uses Go's embed directive to include frontend assets directly in the binary, eliminating external dependencies for the web UI.

**Security Features**: CSRF protection, CORS restrictions to localhost origins, API key sanitization in responses, and secure temporary file handling for imports/exports.

**Template System**: Extensible template system allowing both built-in and custom templates for different use cases with protection against overwriting builtin templates.

**State Management**: Maintains application state across commands with proper recovery mechanisms and history tracking.

**Error Handling**: Consistent error handling with user-friendly messages and proper exit codes.

## Development Notes

### Dependencies
- `github.com/spf13/cobra` - CLI framework
- `github.com/manifoldco/promptui` - Interactive prompts
- `github.com/fatih/color` - Terminal colors
- `gopkg.in/yaml.v3` - YAML processing
- `github.com/BurntSushi/toml` - TOML configuration parsing

### Testing Strategy
- Unit tests for each internal package
- Mock-based testing for external dependencies
- Integration tests for CLI commands
- Coverage reporting with Go's built-in tools

### Build Process
The project uses a hybrid npm/Go build system:
1. npm scripts orchestrate the build process
2. Code validation with Go formatting checks
3. Local build testing before cross-compilation
4. Go cross-compilation creates platform-specific binaries for Darwin/Linux/Windows on AMD64/ARM64
5. npm packaging handles distribution and installation

### File Structure Conventions
- Commands in `cmd/` follow `[command].go` naming
- Internal packages are feature-organized
- Tests use `_test.go` suffix
- Build artifacts go in `bin/` directory
- Scripts in `scripts/` directory

### Configuration Schema
Profiles contain comprehensive configuration including API settings, model parameters, reasoning effort settings, and response storage options. The configuration supports:

**Core API Configuration:**
- `api_key` - OpenAI API key (sanitized in web responses)
- `base_url` - API endpoint URL (default: https://api.openai.com/v1)
- `model` - AI model identifier (gpt-4, gpt-5, etc.)

**Advanced Model Settings:**
- `model_reasoning_effort` - Model reasoning effort configuration
- `disable_response_storage` - Control response storage behavior
- `requires_openai_auth` - Whether the profile requires OpenAI authentication

**Security Features:**
- API keys are sanitized in web interface responses (showing only first 8 and last 4 characters)
- Secure temporary file handling for import/export operations
- CSRF tokens for state-changing web operations

See the `Config` struct in `internal/config/manager.go` for the complete schema.

## Web Interface Architecture

### API Endpoints
The web interface provides RESTful API endpoints for full application functionality:

**Profile Management:**
- `GET /api/profiles` - List all profiles with current status
- `POST /api/profiles` - Create new profile
- `GET /api/profiles/{name}` - Get specific profile details
- `PUT /api/profiles/{name}` - Update profile configuration
- `DELETE /api/profiles/{name}` - Delete profile
- `POST /api/profiles/{name}/activate` - Activate profile

**Template Management:**
- `GET /api/templates` - List all templates (builtin and custom)
- `POST /api/templates` - Create custom template
- `GET /api/templates/{name}` - Get template details
- `PUT /api/templates/{name}` - Update custom template
- `DELETE /api/templates/{name}` - Delete custom template

**System Operations:**
- `GET /api/state` - Get current system state and statistics
- `GET /api/history` - Get usage history (last 50 entries)
- `GET /api/dashboard?period=7d` - Get dashboard analytics and metrics (supports 24h, 7d, 30d periods)
- `POST /api/test/{name}` - Test profile configuration
- `POST /api/import` - Import profile from uploaded file
- `GET /api/export/{name}` - Export profile to downloadable file
- `GET /api/csrf-token` - Get CSRF token for secure operations

### Frontend Architecture
- Modern pixel-themed single-page application with dashboard analytics
- Embedded assets using Go's embed directive with Chart.js integration
- Cache busting support with debug mode
- Dark/light theme toggle with localStorage persistence
- Interactive dashboard with usage charts and health metrics
- Drag-and-drop file upload for profile import
- Real-time testing and validation feedback
- Statistical visualizations with configurable time periods (24h/7d/30d)