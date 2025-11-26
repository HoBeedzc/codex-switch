#!/usr/bin/env node

/**
 * Pre-uninstall script for codex-switch
 * 
 * This script cleans up codex-switch configuration files when uninstalling via npm.
 * 
 * By default, it preserves the profiles directory (which contains user configurations
 * and API keys). Set the environment variable to remove profiles as well:
 * 
 *   CODEX_SWITCH_UNINSTALL_FULL=1 npm uninstall -g @hobeeliu/codex-switch
 * 
 * To skip cleanup entirely:
 * 
 *   CODEX_SWITCH_SKIP_CLEANUP=1 npm uninstall -g @hobeeliu/codex-switch
 */

const fs = require('fs');
const path = require('path');
const os = require('os');

// Configuration
const CONFIG_DIR_NAME = '.codex-switch';
const PROFILES_DIR_NAME = 'profiles';
const TEMPLATES_DIR_NAME = 'templates';
const STATE_FILE_NAME = 'state.yaml';
const HISTORY_FILE_NAME = 'history.yaml';
const UPDATE_CACHE_FILE_NAME = 'update_cache.yaml';

// Environment variables
const SKIP_CLEANUP = process.env.CODEX_SWITCH_SKIP_CLEANUP === '1' || 
                     process.env.CODEX_SWITCH_SKIP_CLEANUP === 'true';
const FULL_CLEANUP = process.env.CODEX_SWITCH_UNINSTALL_FULL === '1' || 
                     process.env.CODEX_SWITCH_UNINSTALL_FULL === 'true';

/**
 * Remove a file if it exists
 * @param {string} filePath 
 * @returns {boolean} true if deleted, false otherwise
 */
function removeFile(filePath) {
  try {
    if (fs.existsSync(filePath)) {
      fs.unlinkSync(filePath);
      return true;
    }
  } catch (err) {
    console.warn(`  Warning: Failed to remove ${filePath}: ${err.message}`);
  }
  return false;
}

/**
 * Remove a directory recursively if it exists
 * @param {string} dirPath 
 * @returns {boolean} true if deleted, false otherwise
 */
function removeDirectory(dirPath) {
  try {
    if (fs.existsSync(dirPath)) {
      fs.rmSync(dirPath, { recursive: true, force: true });
      return true;
    }
  } catch (err) {
    console.warn(`  Warning: Failed to remove ${dirPath}: ${err.message}`);
  }
  return false;
}

/**
 * Main cleanup function
 */
function cleanup() {
  // Skip cleanup if requested
  if (SKIP_CLEANUP) {
    console.log('\n[codex-switch] Skipping cleanup (CODEX_SWITCH_SKIP_CLEANUP=1)');
    console.log(`[codex-switch] Configuration remains at: ~/${CONFIG_DIR_NAME}/\n`);
    return;
  }

  const homeDir = os.homedir();
  const configDir = path.join(homeDir, CONFIG_DIR_NAME);

  // Check if config directory exists
  if (!fs.existsSync(configDir)) {
    console.log('\n[codex-switch] No configuration found. Nothing to clean up.\n');
    return;
  }

  console.log('\n[codex-switch] Cleaning up configuration files...\n');

  let deletedCount = 0;

  // Files to always delete
  const filesToDelete = [
    path.join(configDir, STATE_FILE_NAME),
    path.join(configDir, HISTORY_FILE_NAME),
    path.join(configDir, UPDATE_CACHE_FILE_NAME),
  ];

  // Directories to always delete
  const dirsToDelete = [
    path.join(configDir, TEMPLATES_DIR_NAME),
  ];

  // Add profiles directory if full cleanup
  if (FULL_CLEANUP) {
    dirsToDelete.push(path.join(configDir, PROFILES_DIR_NAME));
  }

  // Delete files
  for (const file of filesToDelete) {
    if (removeFile(file)) {
      console.log(`  Removed: ${file}`);
      deletedCount++;
    }
  }

  // Delete directories
  for (const dir of dirsToDelete) {
    if (removeDirectory(dir)) {
      console.log(`  Removed: ${dir}`);
      deletedCount++;
    }
  }

  // Try to remove the base directory if it's empty (only in full cleanup mode)
  if (FULL_CLEANUP) {
    try {
      const remaining = fs.readdirSync(configDir);
      if (remaining.length === 0) {
        fs.rmdirSync(configDir);
        console.log(`  Removed: ${configDir}`);
        deletedCount++;
      }
    } catch (err) {
      // Ignore errors when trying to remove base directory
    }
  }

  console.log('');

  if (deletedCount > 0) {
    console.log(`[codex-switch] Successfully cleaned up ${deletedCount} item(s).`);
  } else {
    console.log('[codex-switch] No items to clean up.');
  }

  // Show info about preserved profiles
  if (!FULL_CLEANUP) {
    const profilesDir = path.join(configDir, PROFILES_DIR_NAME);
    if (fs.existsSync(profilesDir)) {
      console.log('');
      console.log(`[codex-switch] Profiles directory preserved: ${profilesDir}`);
      console.log('[codex-switch] To remove profiles as well, reinstall and uninstall with:');
      console.log('');
      console.log('  CODEX_SWITCH_UNINSTALL_FULL=1 npm uninstall -g @hobeeliu/codex-switch');
      console.log('');
      console.log('[codex-switch] Or manually delete the directory:');
      console.log(`  rm -rf ${configDir}`);
    }
  }

  console.log('');
}

// Run cleanup
cleanup();
