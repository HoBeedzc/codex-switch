# Codex Switch

[![npm version](https://badge.fury.io/js/codex-switch.svg)](https://badge.fury.io/js/codex-switch)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A powerful CLI tool for managing multiple Codex configuration profiles, allowing seamless switching between different AI coding environments and settings.

## Features

- ✨ **Profile Management**: Create, edit, and switch between multiple Codex configurations
- 🚀 **Template System**: Built-in templates for common use cases (development, production, creative, etc.)
- 🔄 **Import/Export**: Share profiles using `.cxs` files
- 🧪 **Configuration Testing**: Validate API connectivity and authentication
- 📝 **Rich CLI**: Interactive commands with prompts and validation
- 🔒 **Secure**: Optional exclusion of sensitive data during export
- 📊 **History Tracking**: Keep track of profile changes and usage
- 🌍 **Cross-Platform**: Works on macOS, Linux, and Windows

## Installation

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
go build -o codex-switch .
```

## Quick Start

1. **Initialize the configuration directory:**
   ```bash
   codex-switch init
   ```

2. **Create your first profile:**
   ```bash
   codex-switch new my-profile
   ```

3. **Switch to your profile:**
   ```bash
   codex-switch use my-profile
   ```

4. **List all profiles:**
   ```bash
   codex-switch list
   ```

## Commands

### Profile Management

#### `codex-switch new [profile-name]`
Create a new profile with interactive configuration.

```bash
# Interactive creation
codex-switch new

# Create with name
codex-switch new development

# Create from template
codex-switch new prod-config --template production

# Create with specific settings
codex-switch new test --model code-davinci-002 --temperature 0.5
```

**Options:**
- `-d, --description`: Profile description
- `-t, --template`: Template to use (basic, advanced, development, production, creative, conservative)
- `-e, --empty`: Create empty profile
- `-i, --interactive`: Force interactive mode
- `-m, --model`: Codex model to use
- `--api-key`: API key
- `--base-url`: Base URL for API
- `--max-tokens`: Maximum tokens
- `--temperature`: Temperature setting
- `--tags`: Tags for the profile

#### `codex-switch use [profile-name]`
Switch to a specific profile.

```bash
# Switch to profile
codex-switch use development

# Interactive selection
codex-switch use
```

#### `codex-switch list`
List all available profiles.

```bash
# Basic list
codex-switch list

# Verbose output with details
codex-switch list --verbose

# Show only current profile
codex-switch list --current
```

**Options:**
- `-v, --verbose`: Show detailed information
- `-c, --current`: Show only current profile

#### `codex-switch current`
Show the currently active profile.

```bash
# Show current profile
codex-switch current

# Show only the name
codex-switch current --name-only

# Show with full configuration
codex-switch current --verbose
```

#### `codex-switch view [profile-name]`
View profile configuration.

```bash
# View specific profile
codex-switch view my-profile

# View as YAML
codex-switch view my-profile --yaml

# View only configuration section
codex-switch view my-profile --config-only
```

#### `codex-switch edit [profile-name]`
Edit profile configuration in your default editor.

```bash
# Edit profile
codex-switch edit my-profile

# Use specific editor
codex-switch edit my-profile --editor vim
```

### Profile Operations

#### `codex-switch cp <source> <destination>`
Copy a profile.

```bash
# Copy profile
codex-switch cp development staging

# Force overwrite if destination exists
codex-switch cp dev prod --force
```

#### `codex-switch mv <old-name> <new-name>`
Rename a profile.

```bash
# Rename profile
codex-switch mv old-name new-name

# Force overwrite
codex-switch mv dev production --force
```

#### `codex-switch rm <profile-name>`
Remove a profile.

```bash
# Remove profile with confirmation
codex-switch rm old-profile

# Force removal without confirmation
codex-switch rm old-profile --force
```

### Import/Export

#### `codex-switch export <profile-name> [output-file]`
Export a profile to a file.

```bash
# Export to default file (profile-name.cxs)
codex-switch export my-profile

# Export to specific file
codex-switch export my-profile ~/backup.cxs

# Include sensitive data
codex-switch export my-profile --include-secrets

# Export as YAML
codex-switch export my-profile config.yaml --format yaml
```

#### `codex-switch import <file-path> [profile-name]`
Import a profile from a file.

```bash
# Import with original name
codex-switch import backup.cxs

# Import with new name
codex-switch import backup.cxs new-profile

# Force overwrite existing
codex-switch import backup.cxs --force

# Allow renaming if conflict
codex-switch import backup.cxs --rename
```

### Testing

#### `codex-switch test [profile-name]`
Test profile configuration.

```bash
# Test current profile
codex-switch test

# Test specific profile
codex-switch test my-profile

# Test with verbose output
codex-switch test my-profile --verbose

# Test all profiles
codex-switch test --all

# Custom timeout
codex-switch test my-profile --timeout 60
```

### Initialization

#### `codex-switch init`
Initialize the configuration directory structure.

```bash
codex-switch init
```

## Configuration

Codex Switch stores configurations in `~/.codex-switch/` with the following structure:

```
~/.codex-switch/
├── profiles/           # Profile configurations (.yaml files)
├── templates/          # Configuration templates
├── backups/           # Automatic backups
├── state.yaml         # Current state and active profile
└── history.yaml       # Command history
```

### Profile Configuration

Each profile contains:

```yaml
name: my-profile
description: "My development configuration"
created_at: 2024-01-01T12:00:00Z
updated_at: 2024-01-01T12:00:00Z
tags:
  - development
  - testing
config:
  api_key: "your-api-key"
  base_url: "https://api.openai.com/v1"
  model: "code-davinci-002"
  max_tokens: 2048
  temperature: 0.7
  top_p: 1.0
  frequency_penalty: 0.0
  presence_penalty: 0.0
  timeout: 30
  retry_attempts: 3
  retry_delay: 1
  enable_streaming: true
  enable_auto_save: true
  log_level: "info"
  output_format: "json"
  custom_headers:
    User-Agent: "codex-switch/1.0.0"
  workspace_settings:
    editor: "vscode"
  plugin_configuration:
    highlight_syntax: true
```

### Built-in Templates

Codex Switch includes several built-in templates:

- **basic**: General-purpose configuration with standard settings
- **advanced**: Enhanced configuration with additional features
- **development**: Development-focused with verbose logging
- **production**: Production-ready with optimal settings
- **creative**: High creativity for experimental code generation
- **conservative**: Low-risk configuration for predictable results

## Examples

### Creating a Development Profile

```bash
# Create a development profile with interactive setup
codex-switch new development --template development --interactive

# Set as active
codex-switch use development

# Test the configuration
codex-switch test development --verbose
```

### Sharing Profiles

```bash
# Export profile for sharing (without secrets)
codex-switch export my-config shared-config.cxs

# Import on another machine
codex-switch import shared-config.cxs

# Use the imported profile
codex-switch use my-config
```

### Managing Multiple Environments

```bash
# Create profiles for different environments
codex-switch new dev --template development
codex-switch new staging --template advanced  
codex-switch new prod --template production

# Switch between them
codex-switch use dev     # For development
codex-switch use staging # For testing
codex-switch use prod    # For production

# View all profiles
codex-switch list --verbose
```

## API Reference

### Configuration Fields

| Field | Type | Description | Default |
|-------|------|-------------|---------|
| `api_key` | string | OpenAI API key | - |
| `base_url` | string | API base URL | https://api.openai.com/v1 |
| `model` | string | Codex model name | code-davinci-002 |
| `max_tokens` | integer | Maximum tokens to generate | 2048 |
| `temperature` | float | Creativity level (0.0-2.0) | 0.7 |
| `top_p` | float | Nucleus sampling (0.0-1.0) | 1.0 |
| `frequency_penalty` | float | Frequency penalty (-2.0-2.0) | 0.0 |
| `presence_penalty` | float | Presence penalty (-2.0-2.0) | 0.0 |
| `timeout` | integer | Request timeout in seconds | 30 |
| `retry_attempts` | integer | Number of retry attempts | 3 |
| `retry_delay` | integer | Delay between retries in seconds | 1 |
| `enable_streaming` | boolean | Enable response streaming | true |
| `enable_auto_save` | boolean | Auto-save responses | true |
| `log_level` | string | Logging level (debug, info, warn, error) | info |
| `output_format` | string | Output format (json, text) | json |
| `custom_headers` | map | Custom HTTP headers | {} |

## Troubleshooting

### Common Issues

1. **Profile not found**
   ```bash
   # List all profiles to check spelling
   codex-switch list
   
   # Initialize if directory is missing
   codex-switch init
   ```

2. **API connection failed**
   ```bash
   # Test the configuration
   codex-switch test my-profile --verbose
   
   # Check API key and base URL
   codex-switch view my-profile
   ```

3. **Permission errors**
   ```bash
   # Check directory permissions
   ls -la ~/.codex-switch/
   
   # Reinitialize if needed
   codex-switch init
   ```

### Debug Mode

Enable verbose output for troubleshooting:

```bash
# Test with detailed output
codex-switch test my-profile --verbose

# View full configuration
codex-switch view my-profile --yaml
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Development

### Prerequisites

- Go 1.23 or later
- Node.js 14.0 or later (for npm packaging)

### Building

```bash
# Install dependencies
go mod download

# Build for current platform
go build -o codex-switch .

# Build for all platforms
./scripts/build.sh

# Run tests
go test ./...
```

### Testing

```bash
# Run all tests
go test -v ./...

# Test specific package
go test -v ./internal/config

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Inspired by [cc-switch](https://github.com/xavidop/cc-switch) for Claude configurations
- Built with [Cobra](https://github.com/spf13/cobra) CLI framework
- Uses [promptui](https://github.com/manifoldco/promptui) for interactive prompts