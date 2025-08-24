#!/usr/bin/env node

const fs = require('fs');
const path = require('path');
const { execSync } = require('child_process');

const BINARY_NAME = 'codex-switch';

// Platform and architecture mappings
const PLATFORMS = [
  { goos: 'darwin', goarch: 'amd64', name: 'darwin-amd64' },
  { goos: 'darwin', goarch: 'arm64', name: 'darwin-arm64' },
  { goos: 'linux', goarch: 'amd64', name: 'linux-amd64' },
  { goos: 'linux', goarch: 'arm64', name: 'linux-arm64' },
  { goos: 'linux', goarch: 'arm', name: 'linux-arm' },
  { goos: 'windows', goarch: 'amd64', name: 'windows-amd64' },
  { goos: 'windows', goarch: 'arm64', name: 'windows-arm64' }
];

function buildBinary(platform) {
  const { goos, goarch, name } = platform;
  const extension = goos === 'windows' ? '.exe' : '';
  const outputName = `${BINARY_NAME}-${name}${extension}`;
  const outputPath = path.join('dist', outputName);

  console.log(`Building ${outputName}...`);

  try {
    // Set environment variables for cross-compilation
    const env = {
      ...process.env,
      GOOS: goos,
      GOARCH: goarch,
      CGO_ENABLED: '0'
    };

    // Build command
    const cmd = `go build -ldflags="-s -w" -o "${outputPath}" .`;
    
    execSync(cmd, { 
      env,
      stdio: 'pipe'
    });

    console.log(`✓ Built ${outputName}`);
    return true;

  } catch (error) {
    console.error(`✗ Failed to build ${outputName}: ${error.message}`);
    return false;
  }
}

function main() {
  console.log('Building codex-switch for multiple platforms...\n');

  // Create dist directory
  const distDir = path.join(__dirname, '..', 'dist');
  if (!fs.existsSync(distDir)) {
    fs.mkdirSync(distDir, { recursive: true });
  }

  // Change to project root
  process.chdir(path.join(__dirname, '..'));

  // Build for all platforms
  let successCount = 0;
  for (const platform of PLATFORMS) {
    if (buildBinary(platform)) {
      successCount++;
    }
  }

  console.log(`\nBuild complete: ${successCount}/${PLATFORMS.length} binaries built successfully.`);
  console.log(`Binaries are available in the 'dist' directory.`);

  if (successCount < PLATFORMS.length) {
    process.exit(1);
  }
}

// Run if called directly
if (require.main === module) {
  main();
}

module.exports = { buildBinary, PLATFORMS };