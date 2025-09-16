#!/usr/bin/env node

const { execSync } = require('child_process');
const fs = require('fs');
const path = require('path');
const os = require('os');

// Get platform and architecture information
const platform = os.platform();
const arch = os.arch();

// Platform mapping
const platformMap = {
  'darwin': 'darwin',
  'linux': 'linux',
  'win32': 'windows'
};

const archMap = {
  'x64': 'amd64',
  'arm64': 'arm64'
};

// Get target platform
const targetPlatform = platformMap[platform];
const targetArch = archMap[arch];

if (!targetPlatform || !targetArch) {
  console.error(`Unsupported platform: ${platform}-${arch}`);
  process.exit(1);
}

// Build binary file name
const binaryName = platform === 'win32' ? 'codex-switch.exe' : 'codex-switch';
const sourceBinary = `codex-switch-${targetPlatform}-${targetArch}${platform === 'win32' ? '.exe' : ''}`;

// Path settings
const binDir = path.join(__dirname, '..', 'bin');
const sourcePath = path.join(binDir, sourceBinary);
const targetPath = path.join(binDir, binaryName);

try {
  // Check if source file exists
  if (!fs.existsSync(sourcePath)) {
    console.error(`Binary not found: ${sourcePath}`);
    console.error('This package may not support your platform.');
    process.exit(1);
  }

  // Copy and rename binary file
  fs.copyFileSync(sourcePath, targetPath);

  // Set execution permissions (Unix systems)
  if (platform !== 'win32') {
    fs.chmodSync(targetPath, 0o755);
  }

  console.log('✓ codex-switch installed successfully!');
  console.log('');
  console.log('Usage:');
  console.log('Configuration Management:');
  console.log('  codex-switch list                # List all configurations');
  console.log('  codex-switch new <name>          # Create new configuration');
  console.log('  codex-switch use <name>          # Switch to configuration');
  console.log('  codex-switch use -p              # Switch to previous configuration');
  console.log('  codex-switch current             # Show current configuration');
  console.log('  codex-switch view <name>         # View configuration content');
  console.log('  codex-switch edit <name>         # Edit configuration content');
  console.log('');
  console.log('Configuration Operations:');
  console.log('  codex-switch cp <src> <dest>     # Copy configuration');
  console.log('  codex-switch mv <old> <new>      # Rename/move configuration');
  console.log('  codex-switch rm <name>           # Delete configuration');
  console.log('');
  console.log('Import/Export:');
  console.log('  codex-switch export <name> -o file.ccx    # Export configuration');
  console.log('  codex-switch export --all -o file.ccx     # Export all configurations');
  console.log('  codex-switch import file.ccx               # Import configurations');
  console.log('');
  console.log('Template Management:');
  console.log('  codex-switch edit -t <template>  # Edit/create template');
  console.log('  codex-switch edit -t --list      # List available templates');
  console.log('');
  console.log('Run "codex-switch --help" for more information.');

} catch (error) {
  console.error('Installation failed:', error.message);
  process.exit(1);
}