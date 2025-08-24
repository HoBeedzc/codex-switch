#!/usr/bin/env node

const fs = require('fs');
const path = require('path');
const os = require('os');

const BINARY_NAME = 'codex-switch';

function getPlatform() {
  const platform = os.platform();
  return platform;
}

function removeBinary() {
  const binDir = path.join(__dirname, '..', 'bin');
  const extension = getPlatform() === 'win32' ? '.exe' : '';
  const binaryPath = path.join(binDir, BINARY_NAME + extension);

  if (fs.existsSync(binaryPath)) {
    try {
      fs.unlinkSync(binaryPath);
      console.log(`✓ ${BINARY_NAME} binary removed.`);
    } catch (error) {
      console.error(`Failed to remove binary: ${error.message}`);
    }
  }

  // Remove bin directory if empty
  try {
    if (fs.existsSync(binDir)) {
      const files = fs.readdirSync(binDir);
      if (files.length === 0) {
        fs.rmdirSync(binDir);
        console.log('✓ Cleaned up empty bin directory.');
      }
    }
  } catch (error) {
    // Ignore errors when cleaning up
  }
}

console.log(`Uninstalling ${BINARY_NAME}...`);
removeBinary();
console.log('Uninstall complete.');