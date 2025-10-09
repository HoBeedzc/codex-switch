#!/usr/bin/env node
const { spawnSync } = require('child_process');
const path = require('path');
const fs = require('fs');
const os = require('os');

// Platform detection and mapping
const platform = process.platform;
const arch = process.arch;

// Build platform key (align with Go build naming)
let platformKey = `${platform}-${arch}`;

// Platform package mapping
const packageMap = {
  'darwin-x64': '@hobeeliu/codex-switch-darwin-x64',
  'darwin-arm64': '@hobeeliu/codex-switch-darwin-arm64',
  'linux-x64': '@hobeeliu/codex-switch-linux-x64',
  'linux-arm64': '@hobeeliu/codex-switch-linux-arm64',
  'win32-x64': '@hobeeliu/codex-switch-win32-x64',
  'win32-ia32': '@hobeeliu/codex-switch-win32-x64', // Use 64-bit for 32-bit systems
};

const packageName = packageMap[platformKey];
if (!packageName) {
  console.error(`Error: Unsupported platform ${platformKey}`);
  console.error('Supported platforms: darwin (x64/arm64), linux (x64/arm64), win32 (x64)');
  console.error('Please visit https://github.com/HoBeedzc/codex-switch for manual installation');
  process.exit(1);
}

const binaryName = platform === 'win32' ? 'codex-switch.exe' : 'codex-switch';

// Multiple path search strategies for different package managers
const findBinaryPath = () => {
  const possiblePaths = [
    // npm/yarn: nested in node_modules
    path.join(__dirname, '..', 'node_modules', packageName, binaryName),
    // pnpm: try require.resolve first
    (() => {
      try {
        const packagePath = require.resolve(packageName + '/package.json');
        return path.join(path.dirname(packagePath), binaryName);
      } catch {
        return null;
      }
    })(),
    // pnpm: flat structure fallback with version detection
    (() => {
      const currentPath = __dirname;
      const pnpmMatch = currentPath.match(/(.+\.pnpm)[\\/]([^\\//]+)[\\/]/);
      if (pnpmMatch) {
        const pnpmRoot = pnpmMatch[1];
        const packageNameEncoded = packageName.replace('/', '+');

        try {
          // Try to find any version of the package
          const pnpmContents = fs.readdirSync(pnpmRoot);
          const packagePattern = new RegExp(`^${packageNameEncoded.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}@`);
          const matchingPackage = pnpmContents.find(dir => packagePattern.test(dir));

          if (matchingPackage) {
            return path.join(pnpmRoot, matchingPackage, 'node_modules', packageName, binaryName);
          }
        } catch {
          // Fallback to current behavior if directory reading fails
        }
      }
      return null;
    })()
  ].filter(p => p !== null);

  for (const testPath of possiblePaths) {
    if (fs.existsSync(testPath)) {
      return testPath;
    }
  }
  return null;
};

const binaryPath = findBinaryPath();

if (!binaryPath) {
  console.error(`Error: Binary not found for platform ${platformKey}`);
  console.error('This might indicate a failed installation or unsupported platform.');
  console.error('Please try reinstalling: npm install -g @hobeeliu/codex-switch');
  console.error(`Expected package: ${packageName}`);
  process.exit(1);
}

const result = spawnSync(binaryPath, process.argv.slice(2), {
  stdio: 'inherit',
  shell: false
});

process.exit(result.status || 0);