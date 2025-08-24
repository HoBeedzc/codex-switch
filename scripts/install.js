#!/usr/bin/env node

const fs = require('fs');
const path = require('path');
const os = require('os');
const { execSync } = require('child_process');

const BINARY_NAME = 'codex-switch';
const VERSION = require('../package.json').version;

// Platform mappings
const PLATFORMS = {
  'darwin': 'darwin',
  'linux': 'linux',
  'win32': 'windows'
};

const ARCHITECTURES = {
  'x64': 'amd64',
  'arm64': 'arm64',
  'arm': 'arm'
};

function getPlatform() {
  const platform = PLATFORMS[os.platform()];
  if (!platform) {
    throw new Error(`Unsupported platform: ${os.platform()}`);
  }
  return platform;
}

function getArchitecture() {
  const arch = ARCHITECTURES[os.arch()];
  if (!arch) {
    throw new Error(`Unsupported architecture: ${os.arch()}`);
  }
  return arch;
}

function getBinaryName() {
  const platform = getPlatform();
  const arch = getArchitecture();
  const extension = platform === 'windows' ? '.exe' : '';
  return `${BINARY_NAME}-${platform}-${arch}${extension}`;
}

function getDownloadUrl() {
  const binaryName = getBinaryName();
  return `https://github.com/hobee/codex-switch/releases/download/v${VERSION}/${binaryName}`;
}

function downloadBinary() {
  const binDir = path.join(__dirname, '..', 'bin');
  const binaryName = getBinaryName();
  const downloadUrl = getDownloadUrl();
  const targetPath = path.join(binDir, BINARY_NAME + (getPlatform() === 'windows' ? '.exe' : ''));

  console.log(`Installing ${BINARY_NAME} v${VERSION}...`);
  console.log(`Platform: ${getPlatform()}-${getArchitecture()}`);

  // Create bin directory if it doesn't exist
  if (!fs.existsSync(binDir)) {
    fs.mkdirSync(binDir, { recursive: true });
  }

  try {
    // Try to download from GitHub releases
    console.log(`Downloading from: ${downloadUrl}`);
    execSync(`curl -L -o "${targetPath}" "${downloadUrl}"`, { stdio: 'inherit' });
    
    // Make binary executable on Unix-like systems
    if (getPlatform() !== 'windows') {
      fs.chmodSync(targetPath, '755');
    }
    
    console.log(`✓ ${BINARY_NAME} installed successfully!`);
    console.log(`You can now use: ${BINARY_NAME} --help`);
    
  } catch (error) {
    console.error('Failed to download binary from GitHub releases.');
    console.error('This might be a pre-release version or the release assets are not available yet.');
    console.error('');
    console.error('Alternative installation methods:');
    console.error('1. Build from source:');
    console.error('   git clone https://github.com/hobee/codex-switch.git');
    console.error('   cd codex-switch');
    console.error('   go build -o codex-switch');
    console.error('');
    console.error('2. Download manually from:');
    console.error('   https://github.com/hobee/codex-switch/releases');
    
    // Try to build from source if Go is available and we're in development
    if (fs.existsSync(path.join(__dirname, '..', 'go.mod'))) {
      console.log('');
      console.log('Attempting to build from source...');
      try {
        const cwd = path.join(__dirname, '..');
        execSync(`go build -o "${targetPath}" .`, { cwd, stdio: 'inherit' });
        
        // Make binary executable on Unix-like systems
        if (getPlatform() !== 'windows') {
          fs.chmodSync(targetPath, '755');
        }
        
        console.log(`✓ ${BINARY_NAME} built from source successfully!`);
        return;
        
      } catch (buildError) {
        console.error('Failed to build from source. Please install Go and try again.');
      }
    }
    
    process.exit(1);
  }
}

// Check if binary already exists (for development)
const binDir = path.join(__dirname, '..', 'bin');
const targetPath = path.join(binDir, BINARY_NAME + (getPlatform() === 'windows' ? '.exe' : ''));

if (fs.existsSync(targetPath)) {
  console.log(`${BINARY_NAME} is already installed.`);
  process.exit(0);
}

downloadBinary();