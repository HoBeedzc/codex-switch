# Codex Switch

[![npm version](https://badge.fury.io/js/codex-switch.svg)](https://badge.fury.io/js/codex-switch)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A powerful CLI tool for managing multiple Codex configuration profiles and seamlessly switching between different AI coding environments. Perfect for developers working with different projects, environments, or AI models that require distinct configurations.

## ✨ Features

- 🔧 **Profile Management**: Create, edit, copy, move, and delete Codex configuration profiles
- 📋 **Template System**: Built-in templates for common use cases (basic, advanced, development, production, creative, conservative)
- 🔄 **Import/Export**: Share profiles using `.cxs` files with optional secret exclusion
- 🧪 **Configuration Testing**: Validate API connectivity and test profile configurations
- 📝 **Rich CLI Interface**: Interactive commands with prompts, validation, and colorized output
- 🌐 **Web Interface**: Visual management interface accessible at http://localhost:13500
- 🔒 **Secure Configuration**: Handles sensitive data with optional exclusion during export
- 📊 **History & State Tracking**: Keep track of profile changes, usage history, and current state
- 🌍 **Cross-Platform**: Works seamlessly on macOS, Linux, and Windows
- ⚡ **Real Configuration Changes**: Applies actual changes to `~/.codex/` configuration files
- 🎨 **VSCode Integration**: Automatic VSCode settings synchronization with profile switching

## 📦 Installation

### Via npm (Recommended)

```bash
npm install -g codex-switch
```

### Via Go

```bash
go install github.com/hobee/codex-switch@latest
```

### From Source

```bash
git clone https://github.com/hobee/codex-switch.git
cd codex-switch
npm run build
npm install -g .
```

## 🚀 Quick Start

1. **Initialize the configuration directory:**
   ```bash
   codex-switch init
   ```

2. **Create your first profile:**
   ```bash
   codex-switch new my-development-profile --interactive
   ```

3. **Switch to your profile:**
   ```bash
   codex-switch use my-development-profile
   ```

4. **List all profiles:**
   ```bash
   codex-switch list --verbose
   ```

5. **Start the web interface (optional):**
   ```bash
   codex-switch web
   ```

6. **Test your configuration:**
   ```bash
   codex-switch test
   ```

## 📚 Commands Reference

### Web Interface

#### `codex-switch web`
Start a local web server for visual profile management.

```bash
# Start web interface on default port 13500
codex-switch web

# Start on custom port
codex-switch web --port 9090

# Specify custom host
codex-switch web --host 0.0.0.0 --port 8080

# Don't open browser automatically
codex-switch web --no-browser

# Enable debug mode for development
codex-switch web --debug
```

**Features:**
- Visual profile creation and editing
- Easy profile switching with one click
- Configuration validation and testing
- Import/export functionality
- Real-time configuration preview

### Core Profile Management

#### `codex-switch new [profile-name]`
Create a new profile with comprehensive configuration options.

```bash
# Interactive creation with prompts
codex-switch new --interactive

# Create with specific name and description
codex-switch new development-env --description "Development environment settings"

# Create from built-in template
codex-switch new prod-config --template production

# Create with specific model and settings
codex-switch new test-profile --model gpt-4 --temperature 0.5 --max-tokens 4096

# Create empty profile for manual configuration
codex-switch new empty-profile --empty
```

**Available Options:**
- `-d, --description`: Profile description
- `-t, --template`: Use template (basic, advanced, development, production, creative, conservative)
- `-e, --empty`: Create empty profile
- `-i, --interactive`: Force interactive configuration
- `-m, --model`: AI model (gpt-3.5-turbo, gpt-4, gpt-4-turbo, gpt-5, etc.)
- `--api-key`: OpenAI API key
- `--base-url`: API base URL (default: https://api.openai.com/v1)
- `--max-tokens`: Maximum tokens (1-4096)
- `--temperature`: Creativity level (0.0-2.0)
- `--tags`: Comma-separated tags for organization

#### `codex-switch use [profile-name]`
Switch to a profile and apply real configuration changes.

```bash
# Switch to specific profile
codex-switch use development-env

# Interactive selection from available profiles
codex-switch use

# Switch with backup creation
codex-switch use production --backup

# Skip VSCode settings update
codex-switch use my-profile --skip-vscode
```

**What happens when switching:**
- Updates `~/.codex/auth.json` with API credentials
- Updates `~/.codex/config.toml` with model settings
- Synchronizes VSCode settings (unless `--skip-vscode` is used)
- Creates automatic backup of previous configuration
- Updates current profile state

#### `codex-switch list`
Display all available profiles with detailed information.

```bash
# Basic profile listing
codex-switch list

# Detailed view with creation dates and full descriptions
codex-switch list --verbose

# Show only currently active profile
codex-switch list --current

# Alternative short form
codex-switch ls -v
```

#### `codex-switch current`
Show information about the currently active profile.

```bash
# Show current profile details
codex-switch current

# Show only profile name
codex-switch current --name-only

# Show with full configuration
codex-switch current --verbose
```

### Profile Operations

#### `codex-switch view [profile-name]`
View detailed profile configuration.

```bash
# View specific profile
codex-switch view my-profile

# View as YAML format
codex-switch view my-profile --yaml

# View only configuration section
codex-switch view my-profile --config-only
```

#### `codex-switch edit [profile-name]`
Edit profile in your default text editor.

```bash
# Edit profile with default editor
codex-switch edit my-profile

# Use specific editor
codex-switch edit my-profile --editor nano
```

#### `codex-switch cp <source> <destination>`
Copy an existing profile to create a new one.

```bash
# Copy profile
codex-switch cp development staging

# Force overwrite if destination exists
codex-switch cp dev prod --force
```

#### `codex-switch mv <old-name> <new-name>`
Rename an existing profile.

```bash
# Rename profile
codex-switch mv old-name new-name

# Force rename with overwrite
codex-switch mv development prod --force
```

#### `codex-switch rm <profile-name>`
Remove a profile permanently with confirmation.

```bash
# Remove with confirmation prompt (interactive)
codex-switch rm old-profile

# Force removal without confirmation
codex-switch rm unused-profile --force
```

**Safety Features:**
- Interactive confirmation prevents accidental deletion
- Cannot delete currently active profile
- Provides profile information before deletion
- Backup recommendations for important profiles

### Import/Export Operations

#### `codex-switch export <profile-name> [output-file]`
Export profile to shareable file format.

```bash
# Export to default filename (profile-name.cxs)
codex-switch export my-profile

# Export to specific file
codex-switch export production-config ~/backups/prod.cxs

# Include sensitive data (API keys, etc.)
codex-switch export my-profile --include-secrets

# Export as YAML format
codex-switch export my-profile config.yaml --format yaml

# Export with custom metadata
codex-switch export shared-profile --exclude-secrets --format cxs
```

#### `codex-switch import <file-path> [profile-name]`
Import profile from exported file.

```bash
# Import with original name
codex-switch import backup.cxs

# Import with new name
codex-switch import shared-config.cxs team-config

# Force overwrite existing profile
codex-switch import backup.cxs existing-name --force

# Auto-rename if conflict exists
codex-switch import config.cxs --rename
```

### Configuration Testing

#### `codex-switch test [profile-name]`
Test profile configuration and API connectivity.

```bash
# Test current active profile
codex-switch test

# Test specific profile
codex-switch test my-profile

# Test with detailed output and debugging
codex-switch test production-config --verbose

# Test all profiles
codex-switch test --all

# Test with custom timeout
codex-switch test my-profile --timeout 60
```

### System Management

#### `codex-switch init`
Initialize the configuration directory structure.

```bash
# Create initial directory structure and templates
codex-switch init

# Reinitialize with fresh templates
codex-switch init --force
```

## 🗂️ Configuration Structure

Codex Switch stores all configurations in `~/.codex-switch/` with organized structure:

```
~/.codex-switch/
├── profiles/              # Individual profile configurations (.yaml files)
│   ├── development.yaml
│   ├── production.yaml
│   └── creative.yaml
├── templates/             # Built-in and custom templates
│   ├── basic.yaml
│   ├── advanced.yaml
│   ├── development.yaml
│   ├── production.yaml
│   ├── creative.yaml
│   └── conservative.yaml
├── backups/              # Automatic configuration backups
│   └── 2024-01-15_14-30-00/
├── state.yaml            # Current active profile and application state
├── config.yaml           # Global application settings
└── history.yaml          # Command and usage history
```

### Profile Configuration Schema

Each profile contains comprehensive configuration options:

```yaml
name: development-environment
description: "Development environment with verbose logging and creative settings"
created_at: 2024-01-15T14:30:00Z
updated_at: 2024-01-15T16:45:00Z
tags:
  - development
  - testing
  - creative
config:
  # Core API Configuration
  api_key: "sk-your-api-key-here"
  base_url: "https://api.openai.com/v1"
  model: "gpt-4"
  
  # Generation Parameters
  max_tokens: 4096
  temperature: 0.8
  top_p: 0.95
  frequency_penalty: 0.1
  presence_penalty: 0.1
  
  # System Behavior
  system_prompt: "You are a helpful coding assistant focused on clean, efficient code."
  timeout: 60
  retry_attempts: 3
  retry_delay: 2
  
  # Feature Toggles
  enable_streaming: true
  enable_auto_save: true
  
  # Output Configuration
  log_level: "debug"
  output_format: "json"
  
  # Custom Headers
  custom_headers:
    User-Agent: "codex-switch/1.0.0"
    X-Custom-Header: "development-mode"
  
  # Workspace Integration
  workspace_settings:
    editor: "vscode"
    auto_format: true
    syntax_highlighting: true
  
  # Plugin Configuration
  plugin_configuration:
    vscode_config:
      chatgpt.apiBase: "https://api.openai.com/v1"
      chatgpt.config:
        preferred_auth_method: "apikey"
        model: "gpt-4"
        temperature: 0.8
```

### Built-in Templates

Codex Switch includes optimized templates for different use cases:

| Template | Use Case | Key Features |
|----------|----------|--------------|
| **basic** | General purpose | Standard settings, moderate creativity |
| **advanced** | Power users | Enhanced features, custom headers |
| **development** | Development work | Verbose logging, moderate creativity |
| **production** | Production environments | Optimized settings, error handling |
| **creative** | Creative coding | High creativity, experimental features |
| **conservative** | Stable results | Low variability, predictable outputs |

## 🎯 Usage Examples

### Development Workflow

```bash
# Set up development environment
codex-switch new dev-env --template development --interactive
codex-switch use dev-env

# Test the configuration
codex-switch test dev-env --verbose

# Create production variant
codex-switch cp dev-env prod-env
codex-switch edit prod-env  # Adjust for production

# Export for team sharing
codex-switch export dev-env team-development.cxs --exclude-secrets
```

### Multi-Environment Management

```bash
# Create environment-specific profiles
codex-switch new local-dev --template development --model gpt-3.5-turbo
codex-switch new staging --template advanced --model gpt-4
codex-switch new production --template production --model gpt-4

# Quick environment switching
codex-switch use local-dev    # For local development
codex-switch use staging      # For staging tests
codex-switch use production   # For production deployment

# Monitor current environment
codex-switch current --name-only
```

### Team Configuration Sharing

```bash
# Team lead exports standard configuration
codex-switch export team-standard team-config.cxs --exclude-secrets

# Team members import and customize
codex-switch import team-config.cxs my-team-config
codex-switch edit my-team-config  # Add personal API key and preferences
codex-switch use my-team-config
```

### Configuration Backup and Recovery

```bash
# Export all configurations for backup
codex-switch list --verbose  # List all profiles
codex-switch export profile1 backup/profile1.cxs --include-secrets
codex-switch export profile2 backup/profile2.cxs --include-secrets

# Restore from backup on new machine
codex-switch init
codex-switch import backup/profile1.cxs
codex-switch import backup/profile2.cxs
codex-switch use profile1
```

## 🔧 Advanced Configuration

### Custom Templates

Create custom templates in `~/.codex-switch/templates/`:

```yaml
# ~/.codex-switch/templates/my-custom.yaml
name: "custom-template"
description: "My custom configuration template"
config:
  model: "gpt-4"
  temperature: 0.9
  max_tokens: 2048
  system_prompt: "Custom system prompt for specific use case"
  custom_headers:
    X-Custom-Environment: "specialized"
```

Use custom template:
```bash
codex-switch new my-profile --template my-custom
```

### VSCode Integration

Codex Switch automatically manages VSCode settings when switching profiles:

- Updates `chatgpt.apiBase` setting
- Configures `chatgpt.config` with model and preferences
- Handles authentication method selection
- Maintains workspace-specific settings

Disable VSCode integration:
```bash
codex-switch use my-profile --skip-vscode
```

### Environment Variables

Set default values using environment variables:

```bash
export CODEX_SWITCH_API_KEY="your-default-api-key"
export CODEX_SWITCH_BASE_URL="https://your-custom-endpoint.com"
export CODEX_SWITCH_MODEL="your-preferred-model"
```

## 🔍 API Reference

### Configuration Fields

| Field | Type | Range/Options | Description | Default |
|-------|------|---------------|-------------|---------|
| `api_key` | string | - | OpenAI API key | - |
| `base_url` | string | URL | API endpoint URL | https://api.openai.com/v1 |
| `model` | string | Model names | AI model identifier | gpt-5 |
| `max_tokens` | integer | 1-4096 | Maximum tokens to generate | 2048 |
| `temperature` | float | 0.0-2.0 | Creativity/randomness level | 0.7 |
| `top_p` | float | 0.0-1.0 | Nucleus sampling parameter | 1.0 |
| `frequency_penalty` | float | -2.0-2.0 | Frequency penalty | 0.0 |
| `presence_penalty` | float | -2.0-2.0 | Presence penalty | 0.0 |
| `system_prompt` | string | - | System instruction prompt | - |
| `timeout` | integer | 1-300 | Request timeout (seconds) | 30 |
| `retry_attempts` | integer | 0-10 | Number of retry attempts | 3 |
| `retry_delay` | integer | 1-60 | Delay between retries (seconds) | 1 |
| `enable_streaming` | boolean | true/false | Enable response streaming | true |
| `enable_auto_save` | boolean | true/false | Auto-save responses | true |
| `log_level` | string | debug/info/warn/error | Logging verbosity level | info |
| `output_format` | string | json/text | Response format | json |
| `custom_headers` | map | - | Additional HTTP headers | {} |

## 🐛 Troubleshooting

### Common Issues and Solutions

#### 1. Profile Not Found
```bash
# Check available profiles
codex-switch list

# Initialize if directory is missing  
codex-switch init

# Verify profile name spelling
codex-switch list --verbose
```

#### 2. API Connection Failed
```bash
# Test configuration with detailed output
codex-switch test my-profile --verbose

# Verify API key and endpoint
codex-switch view my-profile --config-only

# Check network connectivity
curl -I https://api.openai.com/v1/models
```

#### 3. Web Interface Issues
```bash
# Check if port is already in use
lsof -i :13500

# Start on different port
codex-switch web --port 8080

# Check web server logs
codex-switch web --debug

# Access via different host
codex-switch web --host 0.0.0.0 --port 13500
```

#### 4. VSCode Integration Issues
```bash
# Skip VSCode integration temporarily
codex-switch use my-profile --skip-vscode

# Check VSCode settings manually
code ~/.vscode/settings.json

# Restart VSCode after profile switch
```

#### 5. Permission Errors
```bash
# Check directory permissions
ls -la ~/.codex-switch/

# Fix permissions if needed
chmod 755 ~/.codex-switch/
chmod 644 ~/.codex-switch/*.yaml

# Reinitialize if needed
codex-switch init --force
```

#### 6. Configuration Corruption
```bash
# Restore from backup
ls ~/.codex-switch/backups/

# Import from exported file
codex-switch import backup-file.cxs --force

# Reset to clean state
rm -rf ~/.codex-switch/
codex-switch init
```

### Debug Mode

Enable verbose output for detailed troubleshooting:

```bash
# Test with full debugging output
codex-switch test my-profile --verbose --timeout 120

# View complete configuration
codex-switch view my-profile --yaml

# Check current state
codex-switch current --verbose
```

### Log Analysis

Check application logs for detailed error information:

```bash
# Check recent command history
cat ~/.codex-switch/history.yaml

# View current application state
cat ~/.codex-switch/state.yaml

# Examine specific profile
cat ~/.codex-switch/profiles/my-profile.yaml
```

## 🤝 Contributing

We welcome contributions! Here's how to get started:

### Development Setup

```bash
# Clone the repository
git clone https://github.com/hobee/codex-switch.git
cd codex-switch

# Install Go dependencies
go mod download

# Install Node.js dependencies for packaging
npm install

# Build the application
npm run build

# Run tests
npm test
```

### Building and Testing

```bash
# Build for current platform
go build -o codex-switch .

# Build for all platforms
npm run build

# Run Go tests with coverage
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Test specific package
go test -v ./internal/config
go test -v ./internal/exporter
go test -v ./internal/importer
```

### Project Structure

```
codex-switch/
├── cmd/                   # CLI command implementations
│   ├── root.go           # Root command and version info
│   ├── list.go           # Profile listing functionality
│   ├── new.go            # Profile creation
│   ├── use.go            # Profile switching
│   ├── view.go           # Profile viewing
│   ├── edit.go           # Profile editing
│   ├── cp.go, mv.go, rm.go # Profile operations
│   ├── import.go, export.go # Import/export functionality
│   ├── test.go           # Configuration testing
│   └── init.go           # Initialization
├── internal/             # Internal packages
│   ├── config/           # Configuration management
│   ├── templates/        # Template system
│   ├── exporter/         # Export functionality
│   ├── importer/         # Import functionality
│   ├── tester/           # Configuration testing
│   └── ui/               # User interface utilities
├── scripts/              # Build and installation scripts
├── main.go               # Application entry point
├── package.json          # NPM packaging configuration
└── go.mod               # Go module definition
```

### Contribution Guidelines

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Write tests for new functionality
4. Ensure all tests pass (`go test ./...`)
5. Update documentation as needed
6. Commit your changes (`git commit -m 'Add amazing feature'`)
7. Push to the branch (`git push origin feature/amazing-feature`)
8. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Inspired by configuration management tools and AI development workflows
- Built with [Cobra](https://github.com/spf13/cobra) CLI framework for robust command-line interface
- Uses [promptui](https://github.com/manifoldco/promptui) for interactive user prompts
- Leverages [color](https://github.com/fatih/color) for beautiful terminal output
- Configuration management powered by [yaml.v3](https://gopkg.in/yaml.v3)

## 📞 Support

- 📚 [Documentation](https://github.com/hobee/codex-switch#readme)
- 🐛 [Issue Tracker](https://github.com/hobee/codex-switch/issues)
- 💬 [Discussions](https://github.com/hobee/codex-switch/discussions)
- 📧 [Email Support](mailto:support@codex-switch.dev)

---

**Made with ❤️ for the AI development community**