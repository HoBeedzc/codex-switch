const fs = require('fs');
const path = require('path');
const os = require('os');

// Silent mode detection
const silent = process.env.npm_config_loglevel === 'silent' ||
               process.env.CODEX_SWITCH_SKIP_POSTINSTALL === '1';

if (!silent) {
  console.log('🚀 Setting up codex-switch...');
}

try {
  const platform = process.platform;
  const arch = process.arch;

  // Determine platform key
  const platformKey = `${platform}-${arch}`;

  const packageMap = {
    'darwin-x64': '@hobeeliu/codex-switch-darwin-x64',
    'darwin-arm64': '@hobeeliu/codex-switch-darwin-arm64',
    'linux-x64': '@hobeeliu/codex-switch-linux-x64',
    'linux-arm64': '@hobeeliu/codex-switch-linux-arm64',
    'win32-x64': '@hobeeliu/codex-switch-win32-x64',
    'win32-ia32': '@hobeeliu/codex-switch-win32-x64', // Use 64-bit for 32-bit
  };

  const packageName = packageMap[platformKey];
  if (!packageName) {
    if (!silent) {
      console.log(`Platform ${platformKey} not supported for auto-setup`);
    }
    process.exit(0);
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

  const sourcePath = findBinaryPath();
  if (!sourcePath) {
    if (!silent) {
      console.log('Binary package not installed, skipping setup');
      console.log('The global codex-switch command will still work via npm');
    }
    process.exit(0);
  }

  // Verify binary is executable (Unix systems)
  if (platform !== 'win32') {
    try {
      const stats = fs.statSync(sourcePath);
      const isExecutable = stats.mode & parseInt('111', 8);
      if (!isExecutable) {
        fs.chmodSync(sourcePath, '755');
      }
    } catch (error) {
      // Silent failure
    }
  }

  if (!silent) {
    console.log('✨ codex-switch is ready!');
    console.log(`📍 Using platform package: ${packageName}`);
    console.log('🎉 You can now use: codex-switch --help');
  }
} catch (error) {
  // Silent failure - don't break installation
  if (!silent) {
    console.log('Note: Could not complete setup');
    console.log('The global codex-switch command will still work.');
  }
}