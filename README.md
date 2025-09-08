# Codex Switch

[中文 README](README.zh.md) | English

[![npm version](https://badge.fury.io/js/codex-switch.svg)](https://badge.fury.io/js/codex-switch)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A powerful CLI tool for managing multiple Codex configuration profiles and seamlessly switching between different AI coding environments. Perfect for developers working with different projects, environments, or AI models that require distinct configurations.

## ✨ Features

- 🔧 **Profile Management**: Create, edit, copy, move, and delete Codex configuration profiles
- 📋 **Template System**: Built-in template for quick profile creation with template copy/rename operations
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
codex-switch new work-env --description "Work environment settings"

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
codex-switch use work-env

# Interactive selection from available profiles
codex-switch use

# Force interactive mode and show current profile
codex-switch use -i

# Skip VSCode settings update
codex-switch use my-profile --skip-vscode
```

**What happens when switching:**
- Updates `~/.codex/auth.json` with API credentials
- Updates `~/.codex/config.toml` with model settings
- Synchronizes VSCode settings (unless `--skip-vscode` is used)
- Updates current profile state
\- In interactive mode (`-i` or no profile arg), the selector shows the currently active profile and defaults the cursor to it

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
Copy an existing profile or template to create a new one.

**Profile Operations:**
```bash
# Copy profile
codex-switch cp work-env staging

# Force overwrite if destination exists
codex-switch cp dev prod --force

# Interactive source selection (shows and defaults to current)
codex-switch cp -i

# No-arg interactive (pick source, then enter new name)
codex-switch cp
```

**Template Operations:**
```bash
# Copy built-in template to custom template
codex-switch cp -t default my-custom-template

# Copy template with default naming (copy-of-{source})
codex-switch cp -t default

# Interactive template selection and naming
codex-switch cp -t

# Force overwrite existing template
codex-switch cp -t my-template updated-template --force

# Copy custom template to another name
codex-switch cp -t my-template team-template
```

**Template Copy Features:**
- ✅ Copy from built-in templates to custom templates
- ✅ Copy between custom templates
- ✅ Interactive selection shows built-in templates marked as "(built-in)"
- ✅ Default destination naming: "copy-of-{source-name}"
- ✅ Built-in template protection (cannot overwrite built-in templates)
- ✅ Force overwrite for custom templates with `--force`

#### `codex-switch mv <old-name> <new-name>`
Rename an existing profile or template.

**Profile Operations:**
```bash
# Rename profile
codex-switch mv old-name new-name

# Force rename with overwrite
codex-switch mv development prod --force

# Interactive source selection (shows and defaults to current)
codex-switch mv -i

# No-arg interactive (pick source, then enter new name)
codex-switch mv
```

**Template Operations:**
```bash
# Rename custom template
codex-switch mv -t my-template my-updated-template

# Interactive template selection (custom templates only)
codex-switch mv -t

# Interactive template selection with specific source
codex-switch mv -t my-template

# Force overwrite when renaming
codex-switch mv -t old-template existing-name --force
```

**Template Rename Features:**
- ✅ Rename custom templates only (built-in templates are protected)
- ✅ Interactive selection shows only custom templates
- ✅ Cannot rename to built-in template names
- ✅ Force overwrite existing custom templates with `--force`
- ✅ YAML content automatically updated with new name
- ⚠️ **Note**: Built-in templates (like "default") cannot be renamed

#### `codex-switch rm <profile-name>`
Remove a profile permanently with confirmation.

```bash
# Remove with confirmation prompt (interactive)
codex-switch rm old-profile

# Force removal without confirmation
codex-switch rm unused-profile --force

# No-arg interactive selection (shows and defaults to current)
codex-switch rm

# Always prompt for confirmation (does not force selector)
codex-switch rm -i my-profile
```

**Safety Features:**
- Interactive confirmation prevents accidental deletion
- Clearly warns when deleting the current active profile
- Provides profile information before deletion
- Backup recommendations for important profiles

### Import/Export Operations

#### `codex-switch export <profile-name> [output-file]`
Export profile to shareable file format.

```bash
# Export to default filename (profile-name.cxs)
codex-switch export my-profile

# Export to specific file
codex-switch export my-config ~/exports/my-config.cxs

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
codex-switch import shared-config.cxs

# Import with new name
codex-switch import shared-config.cxs team-config

# Force overwrite existing profile
codex-switch import shared-config.cxs existing-name --force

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
codex-switch test my-config --verbose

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
│   ├── my-config.yaml
│   └── work-config.yaml
├── templates/             # Built-in and custom templates
│   └── default.yaml
├── state.yaml            # Current active profile and application state
├── config.yaml           # Global application settings
└── history.yaml          # Command and usage history
```

### Profile Configuration Schema

Each profile contains comprehensive configuration options:

```yaml
name: work-environment
description: "Work environment with standard settings"
created_at: 2024-01-15T14:30:00Z
updated_at: 2024-01-15T16:45:00Z
tags:
  - work
  - standard
config:
  # Core API Configuration
  api_key: "sk-your-api-key-here"
  base_url: "https://api.openai.com/v1"
  model: "gpt-5"
  
  # Generation Parameters
  max_tokens: 4096
  temperature: 0.8
  top_p: 0.95
  frequency_penalty: 0.1
  presence_penalty: 0.1
  
  # Output Configuration
  log_level: "debug"
  output_format: "json"
```

### Workspace Integration

```yaml
  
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

Codex Switch includes a default template for quick profile creation and supports custom template management:

| Template | Use Case | Key Features |
|----------|----------|--------------|
| **default** | General purpose | Standard settings for typical usage |

#### Template Management Operations

**Copy Templates:**
- Copy built-in templates to create custom variants
- Copy custom templates for different use cases  
- Built-in templates are protected from overwriting
- Interactive selection with built-in template indicators

**Rename Templates:**
- Rename custom templates only (built-in templates protected)
- Cannot rename to built-in template names
- YAML content automatically updated
- Interactive selection for custom templates

**Template Protection Rules:**
- ✅ Copy FROM built-in templates (like "default") TO custom names
- ❌ Rename built-in templates  
- ❌ Overwrite built-in templates
- ❌ Rename TO built-in template names
- ✅ All operations on custom templates (with confirmation/force flags)

## 🎯 Usage Examples

### Template Management Workflow

```bash
# Create custom template from built-in default
codex-switch cp -t default my-work-template

# Create profile from custom template
codex-switch new work-profile --template my-work-template

# Create variations of templates
codex-switch cp -t my-work-template my-personal-template
codex-switch cp -t my-work-template team-shared-template

# Rename templates for better organization
codex-switch mv -t my-personal-template personal-dev-template
codex-switch mv -t team-shared-template team-standard-template

# Interactive template management
codex-switch cp -t    # Select source and enter destination
codex-switch mv -t    # Select custom template to rename
```

### Basic Workflow

```bash
# Set up a new profile
codex-switch new work-env --template default --interactive
codex-switch use work-env

# Test the configuration
codex-switch test work-env --verbose

# Create a variant for different use
codex-switch cp work-env personal-env
codex-switch edit personal-env  # Adjust settings

# Export for sharing
codex-switch export work-env team-config.cxs --exclude-secrets
```

### Multi-Environment Management

```bash
# Create environment-specific profiles
codex-switch new local-dev --template default --model gpt-3.5-turbo
codex-switch new staging --template default --model gpt-4
codex-switch new production --template default --model gpt-4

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

### Configuration Export and Sharing

```bash
# Export all configurations for sharing
codex-switch list --verbose  # List all profiles  
codex-switch export profile1 shared/profile1.cxs --include-secrets
codex-switch export profile2 shared/profile2.cxs --include-secrets

# Import on new machine
codex-switch init
codex-switch import shared/profile1.cxs
codex-switch import shared/profile2.cxs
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
```

Use custom template:
```bash
codex-switch new my-profile --template default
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
| `log_level` | string | debug/info/warn/error | Logging verbosity level | info |
| `output_format` | string | json/text | Response format | json |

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
# List all available profiles
codex-switch list --verbose

# Import from exported file  
codex-switch import exported-file.cxs --force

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
