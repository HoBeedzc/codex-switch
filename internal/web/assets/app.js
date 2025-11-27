// Codex Switch - Refactored Application JavaScript
// Modular architecture with improved code organization

(function() {
    'use strict';

    // ========================================
    // Application State Management
    // ========================================
    const AppState = {
        profiles: [],
        templates: [],
        currentEditingProfile: null,
        currentEditingTemplate: null,
        isLoading: false,
        csrfToken: null,
        charts: {
            usage: null,
            responseTime: null
        },
        dashboardData: {
            usage: [],
            responseTimes: [],
            testResults: []
        }
    };

    // ========================================
    // Configuration
    // ========================================
    const Config = {
        API_ENDPOINTS: {
            CSRF_TOKEN: '/api/csrf-token',
            VERSION: '/api/version',
            PROFILES: '/api/profiles',
            TEMPLATES: '/api/templates',
            STATE: '/api/state',
            HISTORY: '/api/history',
            DASHBOARD: '/api/dashboard',
            IMPORT: '/api/import',
            EXPORT: '/api/export'
        },
        REFRESH_INTERVAL: 30000, // 30 seconds
        TOAST_DURATION: 5000,    // 5 seconds
        DEBOUNCE_DELAY: 300      // 300ms for search
    };

    // ========================================
    // DOM Cache
    // ========================================
    const DOM = {};
    
    function initializeDOM() {
        // Cache all DOM elements at once
        const elementIds = [
            'currentProfileName', 'refreshBtn', 'themeToggle', 'totalProfiles',
            'activeProfileStat', 'lastUsedStat', 'systemStatus', 'totalTemplates',
            'builtinTemplatesStat', 'customTemplatesStat', 'templatesStatus',
            'searchInput', 'searchResults', 'newProfileBtn', 'profilesGrid',
            'skeletonProfiles', 'emptyState', 'searchTemplatesInput',
            'searchTemplatesResults', 'newTemplateBtn', 'templatesGrid',
            'skeletonTemplates', 'emptyTemplatesState', 'historyList',
            'skeletonHistory', 'themeSelect', 'autoRefresh', 'profileModal',
            'modalTitle', 'modalClose', 'profileForm', 'cancelBtn', 'saveBtn',
            'templateModal', 'templateModalTitle', 'templateModalClose',
            'templateForm', 'templateCancelBtn', 'templateSaveBtn',
            'confirmModal', 'confirmTitle', 'confirmMessage', 'confirmCancel',
            'confirmOk', 'profileName', 'profileDescription', 'apiKey',
            'toggleApiKey', 'baseUrl', 'model', 'templateName',
            'templateDescription', 'templateApiKey', 'toggleTemplateApiKey',
            'templateBaseUrl', 'templateModel', 'toasts', 'usageChart',
            'responseTimeChart', 'importBtn', 'batchExportBtn', 'testAllBtn',
            'importModal', 'importModalClose', 'importDropZone', 'importProgress',
            'importProgressText', 'importProgressFill',
            'batchExportModal', 'batchExportModalClose', 'exportProfilesList',
            'selectAllProfiles', 'batchExportConfirmBtn', 'versionBadge'
        ];
        
        elementIds.forEach(id => {
            DOM[id] = document.getElementById(id);
        });
        
        // Cache element collections
        DOM.navItems = document.querySelectorAll('.nav-item');
        DOM.tabContents = document.querySelectorAll('.tab-content');
    }

    // ========================================
    // API Service
    // ========================================
    const API = {
        async request(url, options = {}) {
            try {
                const headers = {
                    'Content-Type': 'application/json',
                    ...options.headers
                };

                if (AppState.csrfToken && ['POST', 'PUT', 'DELETE'].includes(options.method)) {
                    headers['X-CSRF-Token'] = AppState.csrfToken;
                }

                const response = await fetch(url, { headers, ...options });
                const data = await response.json();
                
                if (!response.ok) {
                    throw new Error(data.error || `HTTP ${response.status}`);
                }
                
                return data;
            } catch (error) {
                console.error('API request failed:', error);
                throw error;
            }
        },
        
        async getCSRFToken() {
            try {
                const response = await fetch(Config.API_ENDPOINTS.CSRF_TOKEN);
                const data = await response.json();
                return data.csrf_token;
            } catch (error) {
                console.error('Failed to get CSRF token:', error);
                return null;
            }
        },
        
        // Profile endpoints
        getProfiles: () => API.request(Config.API_ENDPOINTS.PROFILES),
        getProfile: (name) => API.request(`${Config.API_ENDPOINTS.PROFILES}/${encodeURIComponent(name)}`),
        createProfile: (data) => API.request(Config.API_ENDPOINTS.PROFILES, {
            method: 'POST',
            body: JSON.stringify(data)
        }),
        updateProfile: (name, data) => API.request(`${Config.API_ENDPOINTS.PROFILES}/${encodeURIComponent(name)}`, {
            method: 'PUT',
            body: JSON.stringify(data)
        }),
        deleteProfile: (name) => API.request(`${Config.API_ENDPOINTS.PROFILES}/${encodeURIComponent(name)}`, {
            method: 'DELETE'
        }),
        activateProfile: (name) => API.request(`${Config.API_ENDPOINTS.PROFILES}/${encodeURIComponent(name)}/activate`, {
            method: 'POST'
        }),
        testProfile: (name) => API.request(`/api/test/${encodeURIComponent(name)}`, {
            method: 'POST'
        }),
        
        // Template endpoints
        getTemplates: () => API.request(Config.API_ENDPOINTS.TEMPLATES),
        getTemplate: (name) => API.request(`${Config.API_ENDPOINTS.TEMPLATES}/${encodeURIComponent(name)}`),
        createTemplate: (data) => API.request(Config.API_ENDPOINTS.TEMPLATES, {
            method: 'POST',
            body: JSON.stringify(data)
        }),
        updateTemplate: (name, data) => API.request(`${Config.API_ENDPOINTS.TEMPLATES}/${encodeURIComponent(name)}`, {
            method: 'PUT',
            body: JSON.stringify(data)
        }),
        deleteTemplate: (name) => API.request(`${Config.API_ENDPOINTS.TEMPLATES}/${encodeURIComponent(name)}`, {
            method: 'DELETE'
        }),
        
        // Other endpoints
        getState: () => API.request(Config.API_ENDPOINTS.STATE),
        getHistory: () => API.request(Config.API_ENDPOINTS.HISTORY),
        getDashboard: (period = '7d') => API.request(`${Config.API_ENDPOINTS.DASHBOARD}?period=${period}`),
        getVersion: () => API.request(Config.API_ENDPOINTS.VERSION),
        
        // Import/Export endpoints
        importProfile: (data) => API.request(Config.API_ENDPOINTS.IMPORT, {
            method: 'POST',
            body: JSON.stringify(data)
        }),
        // Export single profile - returns raw file content (not wrapped in APIResponse)
        async exportProfile(name) {
            const response = await fetch(`${Config.API_ENDPOINTS.EXPORT}/${encodeURIComponent(name)}`);
            if (!response.ok) {
                const errorData = await response.json().catch(() => ({}));
                throw new Error(errorData.error || `HTTP ${response.status}`);
            }
            // Backend returns raw export JSON data
            return response.json();
        }
    };

    // ========================================
    // Utility Functions
    // ========================================
    const Utils = {
        formatTimeAgo(dateString) {
            if (!dateString) return '--';
            
            const date = new Date(dateString);
            if (isNaN(date.getTime())) return 'Invalid date';
            
            const diff = Date.now() - date;
            if (diff < 0) return 'Future';
            
            const minutes = Math.floor(diff / 60000);
            const hours = Math.floor(diff / 3600000);
            const days = Math.floor(diff / 86400000);
            
            if (minutes < 1) return 'Just now';
            if (minutes < 60) return `${minutes}m ago`;
            if (hours < 24) return `${hours}h ago`;
            return `${days}d ago`;
        },
        
        sanitizeHtml(text) {
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        },
        
        // Escape text for use in JavaScript string literals within HTML onclick handlers
        // This prevents XSS and syntax errors when names contain quotes, backslashes, etc.
        escapeJsString(text) {
            if (text == null) return '';
            return String(text)
                .replace(/\\/g, '\\\\')     // Escape backslashes first
                .replace(/'/g, "\\'")       // Escape single quotes
                .replace(/"/g, '\\"')       // Escape double quotes
                .replace(/</g, '\\x3c')     // Escape < to prevent HTML injection
                .replace(/>/g, '\\x3e')     // Escape > to prevent HTML injection
                .replace(/\n/g, '\\n')      // Escape newlines
                .replace(/\r/g, '\\r')      // Escape carriage returns
                .replace(/\t/g, '\\t');     // Escape tabs
        },
        
        debounce(func, delay) {
            let timeoutId;
            return function(...args) {
                clearTimeout(timeoutId);
                timeoutId = setTimeout(() => func.apply(this, args), delay);
            };
        }
    };

    // ========================================
    // Toast Notification System
    // ========================================
    const Toast = {
        show(message, type = 'info') {
            const toast = document.createElement('div');
            toast.className = `toast ${type}`;
            
            const icons = {
                success: '✅',
                error: '❌',
                warning: '⚠️',
                info: 'ℹ️'
            };
            
            toast.innerHTML = `
                <span class="toast-icon">${icons[type] || icons.info}</span>
                <span class="toast-message">${Utils.sanitizeHtml(message)}</span>
                <button class="toast-close">&times;</button>
            `;
            
            const closeBtn = toast.querySelector('.toast-close');
            closeBtn.addEventListener('click', () => toast.remove());
            
            DOM.toasts.appendChild(toast);
            
            setTimeout(() => {
                if (toast.parentNode) toast.remove();
            }, Config.TOAST_DURATION);
        }
    };

    // ========================================
    // Version Manager
    // ========================================
    const VersionManager = {
        currentVersion: null,
        latestVersion: null,
        hasUpdate: false,
        
        async check() {
            try {
                const response = await API.getVersion();
                if (response.success && response.data) {
                    this.currentVersion = response.data.current_version;
                    this.latestVersion = response.data.latest_version;
                    this.hasUpdate = response.data.has_update;
                    this.updateUI();
                }
            } catch (error) {
                console.error('Failed to check version:', error);
                // Still show current version from error response or fallback
                this.updateUI();
            }
        },
        
        updateUI() {
            if (!DOM.versionBadge) return;
            
            if (this.currentVersion) {
                DOM.versionBadge.textContent = `v${this.currentVersion}`;
                DOM.versionBadge.title = `Current version: ${this.currentVersion}`;
            }
            
            if (this.hasUpdate && this.latestVersion) {
                DOM.versionBadge.classList.add('has-update');
                DOM.versionBadge.title = `Update available: v${this.latestVersion}\nClick for details`;
                DOM.versionBadge.style.cursor = 'pointer';
                
                // Show update toast notification
                Toast.show(`🎉 New version v${this.latestVersion} available! Run 'codex-switch update' to upgrade.`, 'info');
            } else {
                DOM.versionBadge.classList.remove('has-update');
            }
        },
        
        showUpdateInfo() {
            if (this.hasUpdate && this.latestVersion) {
                Toast.show(
                    `Update available: v${this.currentVersion} → v${this.latestVersion}\n` +
                    `Run 'codex-switch update' in terminal to upgrade.`,
                    'info'
                );
            } else {
                Toast.show(`You are on the latest version (v${this.currentVersion})`, 'success');
            }
        }
    };

    // ========================================
    // Theme Manager
    // ========================================
    const ThemeManager = {
        init() {
            const savedTheme = localStorage.getItem('theme') || 'auto';
            DOM.themeSelect.value = savedTheme;
            this.apply(savedTheme);
        },
        
        apply(theme) {
            const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
            
            if (theme === 'dark' || (theme === 'auto' && prefersDark)) {
                document.documentElement.setAttribute('data-theme', 'dark');
                DOM.themeToggle.innerHTML = '<span class="btn-icon">☀️</span>';
            } else {
                document.documentElement.removeAttribute('data-theme');
                DOM.themeToggle.innerHTML = '<span class="btn-icon">🌙</span>';
            }
            
            localStorage.setItem('theme', theme);
        },
        
        toggle() {
            const currentTheme = localStorage.getItem('theme') || 'auto';
            const newTheme = currentTheme === 'dark' ? 'light' : 'dark';
            this.apply(newTheme);
        }
    };

    // ========================================
    // Profile Manager
    // ========================================
    const ProfileManager = {
        async load() {
            if (AppState.isLoading) return;

            AppState.isLoading = true;
            this.showSkeleton(true);

            try {
                const response = await API.getProfiles();
                AppState.profiles = response.data || [];
                await this.updateCurrent();
                this.render(AppState.profiles);
            } catch (error) {
                console.error('Failed to load profiles:', error);
                Toast.show('Failed to load profiles: ' + error.message, 'error');
            } finally {
                AppState.isLoading = false;
                this.showSkeleton(false);
            }
        },
        
        showSkeleton(show) {
            if (DOM.skeletonProfiles) {
                DOM.skeletonProfiles.style.display = show ? 'block' : 'none';
            }
            if (!show) {
                DOM.profilesGrid.style.display = 'grid';
                DOM.profilesGrid.classList.add('loaded');
            } else {
                DOM.profilesGrid.style.display = 'none';
                DOM.profilesGrid.classList.remove('loaded');
            }
        },
        
        async updateCurrent() {
            try {
                const response = await API.getState();
                const currentProfile = response.data.current_profile;
                DOM.currentProfileName.textContent = currentProfile || 'None';
                DashboardManager.updateStats(currentProfile);
            } catch (error) {
                console.error('Failed to get current profile:', error);
                DOM.currentProfileName.textContent = 'Unknown';
                DashboardManager.updateStats(null);
            }
        },
        
        render(profiles) {
            const searchTerm = DOM.searchInput.value.toLowerCase();
            const filtered = profiles.filter(profile => {
                if (!searchTerm) return true;
                return profile.name.toLowerCase().includes(searchTerm) ||
                       (profile.description && profile.description.toLowerCase().includes(searchTerm)) ||
                       (profile.config.model && profile.config.model.toLowerCase().includes(searchTerm)) ||
                       (profile.is_current && 'active'.includes(searchTerm));
            });

            this.updateSearchResults(filtered.length, profiles.length, searchTerm);

            if (filtered.length === 0) {
                this.showEmptyState(searchTerm);
                return;
            }

            DOM.emptyState.style.display = 'none';
            DOM.profilesGrid.style.display = 'grid';
            DOM.profilesGrid.innerHTML = filtered.map(profile => this.renderCard(profile)).join('');
        },
        
        renderCard(profile) {
            return `
                <div class="profile-card ${profile.is_current ? 'active' : ''}" data-profile="${Utils.sanitizeHtml(profile.name)}">
                    <div class="profile-header">
                        <div class="profile-info">
                            <h3>
                                <span class="profile-status ${profile.is_current ? 'active' : ''}"></span>
                                ${Utils.sanitizeHtml(profile.name)}
                            </h3>
                            ${profile.description ? `<p class="profile-description">${Utils.sanitizeHtml(profile.description)}</p>` : ''}
                        </div>
                        <div class="profile-menu">
                            <button class="profile-menu-btn" data-profile-name="${Utils.sanitizeHtml(profile.name)}">⋮</button>
                        </div>
                    </div>
                    <div class="profile-details">
                        <div class="profile-detail">
                            <span class="profile-detail-label">Model:</span>
                            <span class="profile-detail-value">${Utils.sanitizeHtml(profile.config.model || 'N/A')}</span>
                        </div>
                        <div class="profile-detail">
                            <span class="profile-detail-label">Updated:</span>
                            <span class="profile-detail-value">${Utils.formatTimeAgo(profile.updated_at)}</span>
                        </div>
                    </div>
                    <div class="profile-actions">
                        ${profile.is_current ?
                            '<button class="btn btn-success btn-sm" disabled><span class="btn-icon">✅</span>Active</button>' :
                            `<button class="btn btn-primary btn-sm" onclick="App.activateProfile('${Utils.escapeJsString(profile.name)}')"><span class="btn-icon">🔄</span>Use</button>`
                        }
                        <button class="btn btn-secondary btn-sm" onclick="App.testProfile('${Utils.escapeJsString(profile.name)}')">
                            <span class="btn-icon">🧪</span>Test
                        </button>
                        <button class="btn btn-secondary btn-sm" onclick="App.editProfile('${Utils.escapeJsString(profile.name)}')">
                            <span class="btn-icon">✏️</span>Edit
                        </button>
                        <button class="btn btn-danger btn-sm" onclick="App.deleteProfile('${Utils.escapeJsString(profile.name)}')">
                            <span class="btn-icon">🗑️</span>Delete
                        </button>
                    </div>
                </div>
            `;
        },
        
        updateSearchResults(filtered, total, searchTerm) {
            if (searchTerm && DOM.searchResults) {
                DOM.searchResults.style.display = 'block';
                const resultsText = DOM.searchResults.querySelector('.search-results-text');
                if (resultsText) {
                    resultsText.textContent = `Found ${filtered} of ${total} profiles`;
                }
            } else if (DOM.searchResults) {
                DOM.searchResults.style.display = 'none';
            }
        },
        
        showEmptyState(searchTerm) {
            DOM.profilesGrid.style.display = 'none';
            DOM.emptyState.style.display = 'block';
            
            if (searchTerm) {
                DOM.emptyState.innerHTML = `
                    <div class="empty-icon">🔍</div>
                    <h3>NO PROFILES FOUND</h3>
                    <p>No profiles match your search "${Utils.sanitizeHtml(searchTerm)}"</p>
                    <button class="btn btn-secondary" onclick="document.getElementById('searchInput').value=''; App.loadProfiles();">CLEAR SEARCH</button>
                `;
            } else {
                DOM.emptyState.innerHTML = `
                    <div class="empty-icon">💾</div>
                    <h3>NO PROFILES FOUND</h3>
                    <p>Create your first profile to get started</p>
                    <button class="btn btn-primary" onclick="App.showCreateModal()">CREATE PROFILE</button>
                `;
            }
        },
        
        async activate(name) {
            try {
                await API.activateProfile(name);
                Toast.show(`Profile "${name}" activated successfully`, 'success');
                await this.load();
            } catch (error) {
                console.error('Failed to activate profile:', error);
                Toast.show('Failed to activate profile: ' + error.message, 'error');
            }
        },
        
        async delete(name) {
            const confirmed = await ModalManager.confirm(
                'Delete Profile',
                `Are you sure you want to delete the profile "${name}"? This action cannot be undone.`
            );
            
            if (!confirmed) return;
            
            try {
                await API.deleteProfile(name);
                Toast.show(`Profile "${name}" deleted successfully`, 'success');
                await this.load();
            } catch (error) {
                console.error('Failed to delete profile:', error);
                Toast.show('Failed to delete profile: ' + error.message, 'error');
            }
        },
        
        async test(name) {
            try {
                Toast.show(`Testing profile "${name}"...`, 'info');
                const response = await API.testProfile(name);
                
                if (response.data.success) {
                    Toast.show(`Profile "${name}" test passed`, 'success');
                } else {
                    Toast.show(`Profile "${name}" test failed`, 'warning');
                }
                return response.data.success;
            } catch (error) {
                console.error('Failed to test profile:', error);
                Toast.show('Failed to test profile: ' + error.message, 'error');
                return false;
            }
        },

        async testAll() {
            const profiles = AppState.profiles;
            if (!profiles || profiles.length === 0) {
                Toast.show('No profiles to test', 'warning');
                return;
            }

            Toast.show(`Testing ${profiles.length} profiles...`, 'info');
            
            let passed = 0;
            let failed = 0;

            for (const profile of profiles) {
                try {
                    const response = await API.testProfile(profile.name);
                    if (response.data.success) {
                        passed++;
                    } else {
                        failed++;
                    }
                } catch (error) {
                    failed++;
                }
            }

            if (failed === 0) {
                Toast.show(`All ${passed} profiles passed! ✅`, 'success');
            } else {
                Toast.show(`Test completed: ${passed} passed, ${failed} failed`, failed > passed ? 'error' : 'warning');
            }
        }
    };

    // ========================================
    // Template Manager
    // ========================================
    const TemplateManager = {
        async load() {
            if (AppState.isLoading) return;

            AppState.isLoading = true;
            this.showSkeleton(true);

            try {
                const response = await API.getTemplates();
                AppState.templates = response.data || [];
                this.render(AppState.templates);
                this.updateStats();
            } catch (error) {
                console.error('Failed to load templates:', error);
                Toast.show('Failed to load templates', 'error');
            } finally {
                AppState.isLoading = false;
                this.showSkeleton(false);
            }
        },
        
        showSkeleton(show) {
            if (DOM.skeletonTemplates) {
                DOM.skeletonTemplates.style.display = show ? 'block' : 'none';
            }
            if (!show) {
                DOM.templatesGrid.style.display = 'grid';
                DOM.templatesGrid.classList.add('loaded');
            } else {
                DOM.templatesGrid.style.display = 'none';
                DOM.templatesGrid.classList.remove('loaded');
            }
        },
        
        updateStats() {
            const builtin = AppState.templates.filter(t => t.is_builtin).length;
            const custom = AppState.templates.filter(t => !t.is_builtin).length;

            DOM.totalTemplates.textContent = AppState.templates.length;
            DOM.builtinTemplatesStat.textContent = builtin;
            DOM.customTemplatesStat.textContent = custom;
            DOM.templatesStatus.textContent = 'READY';
        },
        
        render(templates) {
            const searchTerm = DOM.searchTemplatesInput.value.toLowerCase();
            const filtered = templates.filter(template => {
                if (!searchTerm) return true;
                return template.name.toLowerCase().includes(searchTerm) ||
                       (template.description && template.description.toLowerCase().includes(searchTerm)) ||
                       (template.config.model && template.config.model.toLowerCase().includes(searchTerm)) ||
                       (template.is_builtin && 'builtin'.includes(searchTerm)) ||
                       (!template.is_builtin && 'custom'.includes(searchTerm));
            });

            this.updateSearchResults(filtered.length, templates.length, searchTerm);

            if (filtered.length === 0) {
                this.showEmptyState(searchTerm);
                return;
            }

            DOM.templatesGrid.style.display = 'grid';
            DOM.emptyTemplatesState.style.display = 'none';
            DOM.templatesGrid.innerHTML = filtered.map(template => this.renderCard(template)).join('');
        },
        
        renderCard(template) {
            return `
                <div class="profile-card ${template.is_builtin ? 'builtin' : ''}" data-template="${Utils.sanitizeHtml(template.name)}">
                    <div class="profile-header">
                        <div class="profile-info">
                            <h3 class="profile-name">
                                ${template.is_builtin ? '🏭 ' : '🔧 '}${Utils.sanitizeHtml(template.name)}
                            </h3>
                            ${template.description ? `<p class="profile-description">${Utils.sanitizeHtml(template.description)}</p>` : ''}
                        </div>
                        <div class="profile-menu">
                            <button class="profile-menu-btn" data-template-name="${Utils.sanitizeHtml(template.name)}">⋮</button>
                        </div>
                    </div>
                    <div class="profile-details">
                        <div class="profile-detail">
                            <span class="profile-detail-label">Model:</span>
                            <span class="profile-detail-value">${Utils.sanitizeHtml(template.config.model || 'N/A')}</span>
                        </div>
                        <div class="profile-detail">
                            <span class="profile-detail-label">Type:</span>
                            <span class="profile-detail-value">${template.is_builtin ? 'Builtin' : 'Custom'}</span>
                        </div>
                    </div>
                    <div class="profile-actions">
                        <button class="btn btn-primary btn-sm" onclick="App.createProfileFromTemplate('${Utils.escapeJsString(template.name)}')">
                            <span class="btn-icon">💾</span>Create Profile
                        </button>
                        <button class="btn btn-secondary btn-sm" onclick="App.editTemplate('${Utils.escapeJsString(template.name)}')">
                            <span class="btn-icon">✏️</span>Edit
                        </button>
                    </div>
                </div>
            `;
        },
        
        updateSearchResults(filtered, total, searchTerm) {
            if (searchTerm && DOM.searchTemplatesResults) {
                DOM.searchTemplatesResults.style.display = 'block';
                const resultsText = DOM.searchTemplatesResults.querySelector('.search-results-text');
                if (resultsText) {
                    resultsText.textContent = `Found ${filtered} of ${total} templates`;
                }
            } else if (DOM.searchTemplatesResults) {
                DOM.searchTemplatesResults.style.display = 'none';
            }
        },
        
        showEmptyState(searchTerm) {
            DOM.templatesGrid.style.display = 'none';
            DOM.emptyTemplatesState.style.display = 'block';
            
            if (searchTerm) {
                DOM.emptyTemplatesState.innerHTML = `
                    <div class="empty-icon">🔍</div>
                    <h3>NO TEMPLATES FOUND</h3>
                    <p>No templates match your search "${Utils.sanitizeHtml(searchTerm)}"</p>
                    <button class="btn btn-secondary" onclick="document.getElementById('searchTemplatesInput').value=''; App.loadTemplates();">CLEAR SEARCH</button>
                `;
            } else {
                DOM.emptyTemplatesState.innerHTML = `
                    <div class="empty-icon">📋</div>
                    <h3>NO TEMPLATES FOUND</h3>
                    <p>Create your first template to get started</p>
                    <button class="btn btn-primary" onclick="App.showCreateTemplateModal()">CREATE TEMPLATE</button>
                `;
            }
        },
        
        async delete(name) {
            const confirmed = await ModalManager.confirm(
                'Delete Template',
                `Are you sure you want to delete template "${name}"?`
            );
            
            if (!confirmed) return;

            try {
                await API.deleteTemplate(name);
                Toast.show('Template deleted successfully', 'success');
                await this.load();
            } catch (error) {
                console.error('Failed to delete template:', error);
                Toast.show(`Failed to delete template: ${error.message}`, 'error');
            }
        }
    };

    // ========================================
    // Import/Export Manager
    // ========================================
    const ImportExportManager = {
        showImportModal() {
            DOM.importModal.style.display = 'flex';
            DOM.importProgress.style.display = 'none';
        },

        hideImportModal() {
            DOM.importModal.style.display = 'none';
        },

        showExportModal() {
            DOM.batchExportModal.style.display = 'flex';
            this.populateExportList();
        },

        hideExportModal() {
            DOM.batchExportModal.style.display = 'none';
        },

        populateExportList() {
            if (!DOM.exportProfilesList) return;
            
            DOM.exportProfilesList.innerHTML = AppState.profiles.map(profile => `
                <label class="export-profile-item">
                    <input type="checkbox" class="export-checkbox" value="${Utils.sanitizeHtml(profile.name)}">
                    <span class="export-profile-name">${Utils.sanitizeHtml(profile.name)}</span>
                    <span class="export-profile-model">${Utils.sanitizeHtml(profile.config.model || 'N/A')}</span>
                </label>
            `).join('');
        },

        toggleSelectAll() {
            const checkboxes = DOM.exportProfilesList.querySelectorAll('.export-checkbox');
            const selectAll = DOM.selectAllProfiles.checked;
            checkboxes.forEach(cb => cb.checked = selectAll);
        },

        async handleFileDrop(e) {
            e.preventDefault();
            e.stopPropagation();
            
            DOM.importDropZone.classList.remove('drag-over');
            
            const files = e.dataTransfer?.files || e.target?.files;
            if (!files || files.length === 0) return;

            const file = files[0];
            if (!file.name.endsWith('.json')) {
                Toast.show('Please select a JSON file', 'error');
                return;
            }

            await this.importFile(file);
        },

        async importFile(file) {
            try {
                DOM.importProgress.style.display = 'block';
                DOM.importProgressText.textContent = 'Reading file...';
                DOM.importProgressFill.style.width = '30%';

                const text = await file.text();
                const data = JSON.parse(text);

                DOM.importProgressText.textContent = 'Importing profile...';
                DOM.importProgressFill.style.width = '60%';

                const response = await API.importProfile(data);

                DOM.importProgressFill.style.width = '100%';
                DOM.importProgressText.textContent = 'Import complete!';

                setTimeout(() => {
                    this.hideImportModal();
                    Toast.show('Profile imported successfully', 'success');
                    ProfileManager.load();
                }, 500);
            } catch (error) {
                console.error('Import failed:', error);
                Toast.show('Failed to import profile: ' + error.message, 'error');
                DOM.importProgress.style.display = 'none';
            }
        },

        async exportSelected() {
            const checkboxes = DOM.exportProfilesList.querySelectorAll('.export-checkbox:checked');
            const names = Array.from(checkboxes).map(cb => cb.value);

            if (names.length === 0) {
                Toast.show('Please select at least one profile to export', 'warning');
                return;
            }

            try {
                // Export each profile individually and combine results
                const exportedProfiles = [];
                for (const name of names) {
                    try {
                        const exportData = await API.exportProfile(name);
                        exportedProfiles.push(exportData);
                    } catch (error) {
                        console.error(`Failed to export profile ${name}:`, error);
                        Toast.show(`Failed to export profile "${name}": ${error.message}`, 'error');
                    }
                }

                if (exportedProfiles.length === 0) {
                    Toast.show('No profiles were exported successfully', 'error');
                    return;
                }

                // Create download - single profile as-is, multiple profiles as array
                const exportContent = exportedProfiles.length === 1 
                    ? exportedProfiles[0] 
                    : { profiles: exportedProfiles, exported_at: new Date().toISOString() };
                
                const blob = new Blob([JSON.stringify(exportContent, null, 2)], { type: 'application/json' });
                const url = URL.createObjectURL(blob);
                const a = document.createElement('a');
                a.href = url;
                a.download = names.length === 1 ? `${names[0]}.cxs` : 'profiles-export.cxs';
                document.body.appendChild(a);
                a.click();
                document.body.removeChild(a);
                URL.revokeObjectURL(url);

                Toast.show(`Exported ${exportedProfiles.length} profile(s)`, 'success');
                this.hideExportModal();
            } catch (error) {
                console.error('Export failed:', error);
                Toast.show('Failed to export profiles: ' + error.message, 'error');
            }
        },

        setupDropZone() {
            if (!DOM.importDropZone) return;

            ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(eventName => {
                DOM.importDropZone.addEventListener(eventName, (e) => {
                    e.preventDefault();
                    e.stopPropagation();
                });
            });

            ['dragenter', 'dragover'].forEach(eventName => {
                DOM.importDropZone.addEventListener(eventName, () => {
                    DOM.importDropZone.classList.add('drag-over');
                });
            });

            ['dragleave', 'drop'].forEach(eventName => {
                DOM.importDropZone.addEventListener(eventName, () => {
                    DOM.importDropZone.classList.remove('drag-over');
                });
            });

            DOM.importDropZone.addEventListener('drop', (e) => this.handleFileDrop(e));

            // File input click
            DOM.importDropZone.addEventListener('click', () => {
                const input = document.createElement('input');
                input.type = 'file';
                input.accept = '.json';
                input.onchange = (e) => this.handleFileDrop(e);
                input.click();
            });
        }
    };

    // ========================================
    // Dashboard Manager
    // ========================================
    const DashboardManager = {
        updateStats(currentProfile) {
            DOM.totalProfiles.textContent = AppState.profiles.length;
            DOM.activeProfileStat.textContent = currentProfile || 'NONE';

            if (AppState.profiles.length > 0) {
                const sorted = [...AppState.profiles].sort((a, b) =>
                    new Date(b.updated_at) - new Date(a.updated_at)
                );
                const lastUsed = sorted[0];
                DOM.lastUsedStat.textContent = lastUsed ? Utils.formatTimeAgo(lastUsed.updated_at) : '--';
            } else {
                DOM.lastUsedStat.textContent = '--';
            }

            if (currentProfile && AppState.profiles.length > 0) {
                DOM.systemStatus.textContent = 'ACTIVE';
                DOM.systemStatus.style.color = 'var(--pixel-success)';
            } else if (AppState.profiles.length > 0) {
                DOM.systemStatus.textContent = 'READY';
                DOM.systemStatus.style.color = 'var(--pixel-accent-blue)';
            } else {
                DOM.systemStatus.textContent = 'SETUP';
                DOM.systemStatus.style.color = 'var(--pixel-warning)';
            }
        },
        
        async loadData(period = '7d') {
            try {
                const response = await API.getDashboard(period);
                if (response.success && response.data) {
                    ChartManager.updateUsage(response.data.usage);
                    ChartManager.updateResponseTime(response.data.response_times);
                }
            } catch (error) {
                console.error('Failed to load dashboard data:', error);
                // Use mock data as fallback
                const mockData = this.generateMockData();
                ChartManager.updateUsage(mockData.usage);
                ChartManager.updateResponseTime(mockData.responseTimes);
            }
        },
        
        generateMockData() {
            const profileNames = AppState.profiles.map(p => p.name).slice(0, 6);
            if (profileNames.length === 0) {
                profileNames.push('default', 'development', 'production');
            }

            return {
                usage: profileNames.map(name => ({
                    name: name,
                    count: Math.floor(Math.random() * 50) + 5
                })),
                responseTimes: {
                    fast: Math.floor(Math.random() * 40) + 50,
                    medium: Math.floor(Math.random() * 30) + 20,
                    slow: Math.floor(Math.random() * 20) + 5
                }
            };
        }
    };

    // ========================================
    // Chart Manager
    // ========================================
    const ChartManager = {
        init() {
            if (typeof SimpleChart === 'undefined') {
                console.warn('SimpleChart not loaded, skipping chart initialization');
                return;
            }

            try {
                this.initUsageChart();
                this.initResponseTimeChart();
                this.setupControls();
            } catch (error) {
                console.error('Failed to initialize charts:', error);
            }
        },
        
        initUsageChart() {
            const ctx = DOM.usageChart;
            if (!ctx) return;

            AppState.charts.usage = new SimpleChart(ctx, {
                type: 'bar',
                data: {
                    labels: [],
                    datasets: [{
                        data: [],
                        backgroundColor: [
                            'rgba(76, 158, 247, 0.8)',
                            'rgba(106, 196, 137, 0.8)',
                            'rgba(245, 160, 92, 0.8)',
                            'rgba(234, 107, 93, 0.8)',
                            'rgba(183, 127, 219, 0.8)',
                            'rgba(255, 159, 176, 0.8)'
                        ],
                        borderColor: [
                            'rgba(76, 158, 247, 1)',
                            'rgba(106, 196, 137, 1)',
                            'rgba(245, 160, 92, 1)',
                            'rgba(234, 107, 93, 1)',
                            'rgba(183, 127, 219, 1)',
                            'rgba(255, 159, 176, 1)'
                        ],
                        borderWidth: 2
                    }]
                },
                options: { responsive: true, maintainAspectRatio: false }
            });
        },
        
        initResponseTimeChart() {
            const ctx = DOM.responseTimeChart;
            if (!ctx) return;

            AppState.charts.responseTime = new SimpleChart(ctx, {
                type: 'doughnut',
                data: {
                    labels: ['Fast', 'Medium', 'Slow'],
                    datasets: [{
                        data: [65, 25, 10],
                        backgroundColor: [
                            'rgba(106, 196, 137, 0.8)',
                            'rgba(245, 160, 92, 0.8)',
                            'rgba(234, 107, 93, 0.8)'
                        ],
                        borderColor: [
                            'rgba(106, 196, 137, 1)',
                            'rgba(245, 160, 92, 1)',
                            'rgba(234, 107, 93, 1)'
                        ],
                        borderWidth: 2
                    }]
                },
                options: { responsive: true, maintainAspectRatio: false }
            });
        },
        
        setupControls() {
            document.querySelectorAll('.chart-btn').forEach(btn => {
                btn.addEventListener('click', () => {
                    document.querySelectorAll('.chart-btn').forEach(b => b.classList.remove('active'));
                    btn.classList.add('active');
                    DashboardManager.loadData(btn.dataset.period);
                });
            });
        },
        
        updateUsage(data) {
            if (!AppState.charts.usage) return;
            
            const sorted = data.sort((a, b) => b.count - a.count).slice(0, 6);
            AppState.charts.usage.data.labels = sorted.map(p => p.name);
            AppState.charts.usage.data.datasets[0].data = sorted.map(p => p.count);
            AppState.charts.usage.update();
        },
        
        updateResponseTime(data) {
            if (!AppState.charts.responseTime) return;
            
            AppState.charts.responseTime.data.datasets[0].data = [
                data.fast || 0,
                data.medium || 0,
                data.slow || 0
            ];
            AppState.charts.responseTime.update();
        }
    };

    // ========================================
    // Modal Manager
    // ========================================
    const ModalManager = {
        showProfile(editing = false) {
            AppState.currentEditingProfile = editing ? editing : null;
            DOM.modalTitle.textContent = editing ? 'Edit Profile' : 'Create Profile';
            DOM.saveBtn.querySelector('.btn-text').textContent = editing ? 'Save Changes' : 'Create Profile';
            
            if (!editing) {
                this.resetProfileForm();
            }
            
            DOM.profileModal.classList.add('active');
            DOM.profileName.focus();
        },
        
        hideProfile() {
            DOM.profileModal.classList.remove('active');
            AppState.currentEditingProfile = null;
        },
        
        resetProfileForm() {
            DOM.profileForm.reset();
            DOM.baseUrl.value = 'https://api.codex.com/v1';
            DOM.model.value = 'gpt-5-medium';
        },
        
        async saveProfile() {
            if (!DOM.profileForm.checkValidity()) {
                DOM.profileForm.reportValidity();
                return;
            }
            
            const saveBtn = DOM.saveBtn;
            const spinner = saveBtn.querySelector('.btn-spinner');
            const text = saveBtn.querySelector('.btn-text');
            const originalText = text.textContent;
            
            spinner.style.display = 'inline';
            text.textContent = 'Saving...';
            saveBtn.disabled = true;
            
            try {
                const profileData = {
                    name: DOM.profileName.value,
                    description: DOM.profileDescription.value,
                    config: {
                        api_key: DOM.apiKey.value,
                        base_url: DOM.baseUrl.value,
                        model: DOM.model.value
                    }
                };
                
                if (AppState.currentEditingProfile) {
                    await API.updateProfile(AppState.currentEditingProfile, profileData);
                    Toast.show('Profile updated successfully', 'success');
                } else {
                    await API.createProfile(profileData);
                    Toast.show('Profile created successfully', 'success');
                }
                
                this.hideProfile();
                await ProfileManager.load();
                
            } catch (error) {
                console.error('Failed to save profile:', error);
                Toast.show('Failed to save profile: ' + error.message, 'error');
            } finally {
                spinner.style.display = 'none';
                text.textContent = originalText;
                saveBtn.disabled = false;
            }
        },
        
        confirm(title, message) {
            return new Promise((resolve) => {
                DOM.confirmTitle.textContent = title;
                DOM.confirmMessage.textContent = message;
                DOM.confirmModal.classList.add('active');
                
                const handleConfirm = () => {
                    cleanup();
                    resolve(true);
                };
                
                const handleCancel = () => {
                    cleanup();
                    resolve(false);
                };
                
                const cleanup = () => {
                    DOM.confirmModal.classList.remove('active');
                    DOM.confirmOk.removeEventListener('click', handleConfirm);
                    DOM.confirmCancel.removeEventListener('click', handleCancel);
                };
                
                DOM.confirmOk.addEventListener('click', handleConfirm);
                DOM.confirmCancel.addEventListener('click', handleCancel);
            });
        },
        
        // Template Modal methods
        showTemplate(editing = false) {
            AppState.currentEditingTemplate = editing ? editing : null;
            DOM.templateModalTitle.textContent = editing ? '✏️ EDIT TEMPLATE: ' + editing.toUpperCase() : '📝 CREATE TEMPLATE';
            DOM.templateSaveBtn.querySelector('.btn-text').textContent = editing ? 'Save Changes' : 'Create Template';
            
            if (!editing) {
                this.resetTemplateForm();
            }
            
            DOM.templateModal.classList.add('active');
            DOM.templateName.focus();
        },
        
        hideTemplate() {
            DOM.templateModal.classList.remove('active');
            AppState.currentEditingTemplate = null;
        },
        
        resetTemplateForm() {
            DOM.templateForm.reset();
            DOM.templateBaseUrl.value = 'https://api.openai.com/v1';
            DOM.templateModel.value = 'gpt-5-medium';
        },
        
        async saveTemplate() {
            if (!DOM.templateForm.checkValidity()) {
                DOM.templateForm.reportValidity();
                return;
            }
            
            const saveBtn = DOM.templateSaveBtn;
            const spinner = saveBtn.querySelector('.btn-spinner');
            const text = saveBtn.querySelector('.btn-text');
            const originalText = text.textContent;
            
            spinner.style.display = 'inline';
            text.textContent = 'Saving...';
            saveBtn.disabled = true;
            
            try {
                const templateData = {
                    name: DOM.templateName.value,
                    description: DOM.templateDescription.value,
                    config: {
                        api_key: DOM.templateApiKey.value,
                        base_url: DOM.templateBaseUrl.value,
                        model: DOM.templateModel.value
                    }
                };
                
                if (AppState.currentEditingTemplate) {
                    await API.updateTemplate(AppState.currentEditingTemplate, templateData);
                    Toast.show('Template updated successfully', 'success');
                } else {
                    await API.createTemplate(templateData);
                    Toast.show('Template created successfully', 'success');
                }
                
                this.hideTemplate();
                await TemplateManager.load();
                
            } catch (error) {
                console.error('Failed to save template:', error);
                Toast.show('Failed to save template: ' + error.message, 'error');
            } finally {
                spinner.style.display = 'none';
                text.textContent = originalText;
                saveBtn.disabled = false;
            }
        }
    };

    // ========================================
    // Navigation Manager
    // ========================================
    const NavigationManager = {
        init() {
            DOM.navItems.forEach(item => {
                item.addEventListener('click', () => this.switchTab(item.dataset.tab));
            });
        },
        
        switchTab(tabName) {
            DOM.navItems.forEach(item => {
                item.classList.toggle('active', item.dataset.tab === tabName);
            });
            
            DOM.tabContents.forEach(content => {
                content.classList.toggle('active', content.id === tabName);
            });
            
            if (tabName === 'profiles') {
                ProfileManager.load();
            } else if (tabName === 'templates') {
                TemplateManager.load();
            } else if (tabName === 'history') {
                HistoryManager.load();
            }
        }
    };

    // ========================================
    // History Manager
    // ========================================
    const HistoryManager = {
        async load() {
            if (DOM.skeletonHistory) {
                DOM.skeletonHistory.style.display = 'block';
            }
            DOM.historyList.innerHTML = '';

            try {
                const response = await API.getHistory();
                const history = response.data || [];

                if (history.length === 0) {
                    DOM.historyList.innerHTML = '<div class="empty-state">No history found</div>';
                } else {
                    DOM.historyList.innerHTML = history.map(entry => `
                        <div class="history-item">
                            <div class="history-info">
                                <div class="history-action">${Utils.sanitizeHtml(entry.action)}</div>
                                <div class="history-details">${Utils.sanitizeHtml(entry.details)}</div>
                            </div>
                            <div class="history-timestamp">${Utils.formatTimeAgo(entry.timestamp)}</div>
                        </div>
                    `).join('');
                }

                DOM.historyList.classList.add('loaded');
            } catch (error) {
                console.error('Failed to load history:', error);
                DOM.historyList.innerHTML = '<div class="empty-state">Failed to load history</div>';
            } finally {
                if (DOM.skeletonHistory) {
                    DOM.skeletonHistory.style.display = 'none';
                }
            }
        }
    };

    // ========================================
    // Event Listeners Setup
    // ========================================
    function setupEventListeners() {
        // Header buttons
        DOM.refreshBtn.addEventListener('click', () => {
            const activeTab = document.querySelector('.tab-content.active').id;
            if (activeTab === 'profiles') {
                ProfileManager.load();
                DashboardManager.loadData();
            } else if (activeTab === 'templates') {
                TemplateManager.load();
            } else if (activeTab === 'history') {
                HistoryManager.load();
            }
        });
        
        DOM.themeToggle.addEventListener('click', () => ThemeManager.toggle());
        
        // Search with debounce
        DOM.searchInput.addEventListener('input', 
            Utils.debounce(() => ProfileManager.render(AppState.profiles), Config.DEBOUNCE_DELAY)
        );
        DOM.searchTemplatesInput.addEventListener('input', 
            Utils.debounce(() => TemplateManager.render(AppState.templates), Config.DEBOUNCE_DELAY)
        );
        
        // Profile Modal buttons
        DOM.newProfileBtn.addEventListener('click', () => ModalManager.showProfile());
        DOM.testAllBtn.addEventListener('click', () => ProfileManager.testAll());
        DOM.importBtn.addEventListener('click', () => ImportExportManager.showImportModal());
        DOM.batchExportBtn.addEventListener('click', () => ImportExportManager.showExportModal());
        DOM.modalClose.addEventListener('click', () => ModalManager.hideProfile());
        DOM.cancelBtn.addEventListener('click', () => ModalManager.hideProfile());
        DOM.saveBtn.addEventListener('click', () => ModalManager.saveProfile());
        
        // Template Modal buttons
        DOM.newTemplateBtn.addEventListener('click', () => ModalManager.showTemplate());
        DOM.templateModalClose.addEventListener('click', () => ModalManager.hideTemplate());
        DOM.templateCancelBtn.addEventListener('click', () => ModalManager.hideTemplate());
        DOM.templateSaveBtn.addEventListener('click', () => ModalManager.saveTemplate());
        
        // Import/Export modal buttons
        DOM.importModalClose.addEventListener('click', () => ImportExportManager.hideImportModal());
        DOM.batchExportModalClose.addEventListener('click', () => ImportExportManager.hideExportModal());
        if (DOM.selectAllProfiles) {
            DOM.selectAllProfiles.addEventListener('change', () => ImportExportManager.toggleSelectAll());
        }
        if (DOM.batchExportConfirmBtn) {
            DOM.batchExportConfirmBtn.addEventListener('click', () => ImportExportManager.exportSelected());
        }
        
        // Setup import drop zone
        ImportExportManager.setupDropZone();
        
        // API key toggle (Profile)
        DOM.toggleApiKey.addEventListener('click', () => {
            DOM.apiKey.type = DOM.apiKey.type === 'password' ? 'text' : 'password';
            DOM.toggleApiKey.textContent = DOM.apiKey.type === 'password' ? '👁️' : '🙈';
        });
        
        // API key toggle (Template)
        DOM.toggleTemplateApiKey.addEventListener('click', () => {
            DOM.templateApiKey.type = DOM.templateApiKey.type === 'password' ? 'text' : 'password';
            DOM.toggleTemplateApiKey.textContent = DOM.templateApiKey.type === 'password' ? '👁️' : '🙈';
        });
        
        // Theme select
        DOM.themeSelect.addEventListener('change', (e) => ThemeManager.apply(e.target.value));
        
        // Auto-refresh
        setInterval(() => {
            if (DOM.autoRefresh.checked) {
                ProfileManager.updateCurrent();
            }
        }, Config.REFRESH_INTERVAL);
        
        // Close modals on backdrop click
        DOM.profileModal.addEventListener('click', (e) => {
            if (e.target === DOM.profileModal) ModalManager.hideProfile();
        });
        DOM.templateModal.addEventListener('click', (e) => {
            if (e.target === DOM.templateModal) ModalManager.hideTemplate();
        });
        DOM.importModal.addEventListener('click', (e) => {
            if (e.target === DOM.importModal) ImportExportManager.hideImportModal();
        });
        DOM.batchExportModal.addEventListener('click', (e) => {
            if (e.target === DOM.batchExportModal) ImportExportManager.hideExportModal();
        });
        
        // Version badge click
        if (DOM.versionBadge) {
            DOM.versionBadge.addEventListener('click', () => VersionManager.showUpdateInfo());
        }
    }

    // ========================================
    // Application Initialization
    // ========================================
    async function initialize() {
        initializeDOM();
        
        // Get CSRF token
        AppState.csrfToken = await API.getCSRFToken();
        
        // Initialize managers
        ThemeManager.init();
        NavigationManager.init();
        ChartManager.init();
        
        // Setup event listeners
        setupEventListeners();
        
        // Load initial data
        NavigationManager.switchTab('profiles');
        
        // Check version and updates
        VersionManager.check();
        
        // Load dashboard data after a delay
        setTimeout(() => DashboardManager.loadData(), 500);
    }

    // ========================================
    // Public API
    // ========================================
    window.App = {
        // Profile methods
        activateProfile: (name) => ProfileManager.activate(name),
        editProfile: async (name) => {
            try {
                const response = await API.getProfile(name);
                const profile = response.data;
                
                AppState.currentEditingProfile = profile.name;
                DOM.modalTitle.textContent = 'Edit Profile';
                DOM.saveBtn.querySelector('.btn-text').textContent = 'Save Changes';
                
                // Populate form
                DOM.profileName.value = profile.name;
                DOM.profileDescription.value = profile.description || '';
                DOM.apiKey.value = profile.config.api_key || '';
                DOM.baseUrl.value = profile.config.base_url || '';
                DOM.model.value = profile.config.model || '';
                
                ModalManager.showProfile(name);
            } catch (error) {
                console.error('Failed to load profile for editing:', error);
                Toast.show('Failed to load profile: ' + error.message, 'error');
            }
        },
        deleteProfile: (name) => ProfileManager.delete(name),
        testProfile: (name) => ProfileManager.test(name),
        showCreateModal: () => ModalManager.showProfile(),
        loadProfiles: () => ProfileManager.load(),
        
        // Template methods
        createProfileFromTemplate: async (templateName) => {
            try {
                const response = await API.getTemplate(templateName);
                const template = response.data;
                
                DOM.profileName.value = '';
                DOM.profileDescription.value = template.description || '';
                DOM.apiKey.value = '';
                DOM.baseUrl.value = template.config.base_url || '';
                DOM.model.value = template.config.model || '';
                
                AppState.currentEditingProfile = null;
                DOM.modalTitle.textContent = `📝 CREATE PROFILE FROM ${template.name.toUpperCase()}`;
                DOM.saveBtn.querySelector('.btn-text').textContent = 'Create Profile';
                
                // Show modal directly instead of calling showProfile() to avoid resetProfileForm() clearing the template data
                DOM.profileModal.classList.add('active');
                DOM.profileName.focus();
            } catch (error) {
                console.error('Failed to load template:', error);
                Toast.show(`Failed to load template: ${error.message}`, 'error');
            }
        },
        editTemplate: async (name) => {
            try {
                const response = await API.getTemplate(name);
                const template = response.data;
                
                // Check if it's a builtin template
                if (template.is_builtin) {
                    Toast.show('Cannot edit builtin templates. Create a custom copy instead.', 'warning');
                    return;
                }
                
                AppState.currentEditingTemplate = template.name;
                DOM.templateModalTitle.textContent = '✏️ EDIT TEMPLATE: ' + name.toUpperCase();
                DOM.templateSaveBtn.querySelector('.btn-text').textContent = 'Save Changes';
                
                // Populate form
                DOM.templateName.value = template.name;
                DOM.templateDescription.value = template.description || '';
                DOM.templateApiKey.value = template.config.api_key || '';
                DOM.templateBaseUrl.value = template.config.base_url || '';
                DOM.templateModel.value = template.config.model || '';
                
                ModalManager.showTemplate(name);
            } catch (error) {
                console.error('Failed to load template for editing:', error);
                Toast.show('Failed to load template: ' + error.message, 'error');
            }
        },
        deleteTemplate: (name) => TemplateManager.delete(name),
        showCreateTemplateModal: () => ModalManager.showTemplate(),
        loadTemplates: () => TemplateManager.load()
    };

    // Initialize when DOM is ready
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', initialize);
    } else {
        initialize();
    }

})();
