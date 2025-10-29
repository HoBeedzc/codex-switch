// Application State
let currentEditingProfile = null;
let currentEditingTemplate = null;
let profiles = [];
let templates = [];
let isLoading = false;
let csrfToken = null;

// Dashboard Charts
let usageChart = null;
let responseTimeChart = null;

// Dashboard Data
let dashboardData = {
    usage: [],
    responseTimes: [],
    testResults: []
};

// DOM Elements
const elements = {
    // Navigation
    navItems: document.querySelectorAll('.nav-item'),
    tabContents: document.querySelectorAll('.tab-content'),
    
    // Header
    currentProfileName: document.getElementById('currentProfileName'),
    refreshBtn: document.getElementById('refreshBtn'),
    themeToggle: document.getElementById('themeToggle'),
    
    // Dashboard stats
    totalProfiles: document.getElementById('totalProfiles'),
    activeProfileStat: document.getElementById('activeProfileStat'),
    lastUsedStat: document.getElementById('lastUsedStat'),
    systemStatus: document.getElementById('systemStatus'),
    
    // Templates dashboard stats
    totalTemplates: document.getElementById('totalTemplates'),
    builtinTemplatesStat: document.getElementById('builtinTemplatesStat'),
    customTemplatesStat: document.getElementById('customTemplatesStat'),
    templatesStatus: document.getElementById('templatesStatus'),
    
    // Profiles tab
    searchInput: document.getElementById('searchInput'),
    searchResults: document.getElementById('searchResults'),
    newProfileBtn: document.getElementById('newProfileBtn'),
    profilesGrid: document.getElementById('profilesGrid'),
    loadingProfiles: document.getElementById('loadingProfiles'),
    skeletonProfiles: document.getElementById('skeletonProfiles'),
    emptyState: document.getElementById('emptyState'),

    // Templates tab
    searchTemplatesInput: document.getElementById('searchTemplatesInput'),
    searchTemplatesResults: document.getElementById('searchTemplatesResults'),
    newTemplateBtn: document.getElementById('newTemplateBtn'),
    templatesGrid: document.getElementById('templatesGrid'),
    loadingTemplates: document.getElementById('loadingTemplates'),
    skeletonTemplates: document.getElementById('skeletonTemplates'),
    emptyTemplatesState: document.getElementById('emptyTemplatesState'),

    // History tab
    historyList: document.getElementById('historyList'),
    loadingHistory: document.getElementById('loadingHistory'),
    skeletonHistory: document.getElementById('skeletonHistory'),
    
    // Settings
    themeSelect: document.getElementById('themeSelect'),
    autoRefresh: document.getElementById('autoRefresh'),
    
    // Profile Modal
    profileModal: document.getElementById('profileModal'),
    modalTitle: document.getElementById('modalTitle'),
    modalClose: document.getElementById('modalClose'),
    profileForm: document.getElementById('profileForm'),
    cancelBtn: document.getElementById('cancelBtn'),
    saveBtn: document.getElementById('saveBtn'),
    
    // Template Modal
    templateModal: document.getElementById('templateModal'),
    templateModalTitle: document.getElementById('templateModalTitle'),
    templateModalClose: document.getElementById('templateModalClose'),
    templateForm: document.getElementById('templateForm'),
    templateCancelBtn: document.getElementById('templateCancelBtn'),
    templateSaveBtn: document.getElementById('templateSaveBtn'),
    
    confirmModal: document.getElementById('confirmModal'),
    confirmTitle: document.getElementById('confirmTitle'),
    confirmMessage: document.getElementById('confirmMessage'),
    confirmCancel: document.getElementById('confirmCancel'),
    confirmOk: document.getElementById('confirmOk'),
    
    // Profile form fields
    profileName: document.getElementById('profileName'),
    profileDescription: document.getElementById('profileDescription'),
    apiKey: document.getElementById('apiKey'),
    toggleApiKey: document.getElementById('toggleApiKey'),
    baseUrl: document.getElementById('baseUrl'),
    model: document.getElementById('model'),
    
    // Template form fields
    templateName: document.getElementById('templateName'),
    templateDescription: document.getElementById('templateDescription'),
    templateApiKey: document.getElementById('templateApiKey'),
    toggleTemplateApiKey: document.getElementById('toggleTemplateApiKey'),
    templateBaseUrl: document.getElementById('templateBaseUrl'),
    templateModel: document.getElementById('templateModel'),
    
    // Toast container
    toasts: document.getElementById('toasts')
};

// API Functions
class API {
    static async request(url, options = {}) {
        try {
            const headers = {
                'Content-Type': 'application/json',
                ...options.headers
            };

            // Add CSRF token for state-changing requests
            if (csrfToken && ['POST', 'PUT', 'DELETE'].includes(options.method)) {
                headers['X-CSRF-Token'] = csrfToken;
            }

            const response = await fetch(url, {
                headers,
                ...options
            });
            
            const data = await response.json();
            
            if (!response.ok) {
                throw new Error(data.error || `HTTP ${response.status}`);
            }
            
            return data;
        } catch (error) {
            console.error('API request failed:', error);
            throw error;
        }
    }
    
    static async getCSRFToken() {
        try {
            const response = await fetch('/api/csrf-token');
            const data = await response.json();
            return data.csrf_token;
        } catch (error) {
            console.error('Failed to get CSRF token:', error);
            return null;
        }
    }
    
    static async getProfiles() {
        return this.request('/api/profiles');
    }
    
    static async getProfile(name) {
        return this.request(`/api/profiles/${encodeURIComponent(name)}`);
    }
    
    static async createProfile(profileData) {
        return this.request('/api/profiles', {
            method: 'POST',
            body: JSON.stringify(profileData)
        });
    }
    
    static async updateProfile(name, profileData) {
        return this.request(`/api/profiles/${encodeURIComponent(name)}`, {
            method: 'PUT',
            body: JSON.stringify(profileData)
        });
    }
    
    static async deleteProfile(name) {
        return this.request(`/api/profiles/${encodeURIComponent(name)}`, {
            method: 'DELETE'
        });
    }
    
    static async activateProfile(name) {
        return this.request(`/api/profiles/${encodeURIComponent(name)}/activate`, {
            method: 'POST'
        });
    }
    
    static async getState() {
        return this.request('/api/state');
    }
    
    static async getHistory() {
        return this.request('/api/history');
    }
    
    static async testProfile(name) {
        return this.request(`/api/test/${encodeURIComponent(name)}`, {
            method: 'POST'
        });
    }
    
    // Template API methods
    static async getTemplates() {
        return this.request('/api/templates');
    }
    
    static async getTemplate(name) {
        return this.request(`/api/templates/${encodeURIComponent(name)}`);
    }
    
    static async createTemplate(templateData) {
        return this.request('/api/templates', {
            method: 'POST',
            body: JSON.stringify(templateData)
        });
    }
    
    static async updateTemplate(name, templateData) {
        return this.request(`/api/templates/${encodeURIComponent(name)}`, {
            method: 'PUT',
            body: JSON.stringify(templateData)
        });
    }
    
    static async deleteTemplate(name) {
        return this.request(`/api/templates/${encodeURIComponent(name)}`, {
            method: 'DELETE'
        });
    }
}

// Utility Functions
function formatDate(dateString) {
    return new Date(dateString).toLocaleString();
}

function formatTimeAgo(dateString) {
    // Handle invalid or missing date strings
    if (!dateString) {
        return '--';
    }
    
    const now = new Date();
    const date = new Date(dateString);
    
    // Check if the date is valid
    if (isNaN(date.getTime())) {
        return 'Invalid date';
    }
    
    const diff = now - date;
    
    // Handle future dates or negative differences
    if (diff < 0) {
        return 'Future';
    }
    
    const minutes = Math.floor(diff / (1000 * 60));
    const hours = Math.floor(diff / (1000 * 60 * 60));
    const days = Math.floor(diff / (1000 * 60 * 60 * 24));
    
    if (minutes < 1) return 'Just now';
    if (minutes < 60) return `${minutes}m ago`;
    if (hours < 24) return `${hours}h ago`;
    return `${days}d ago`;
}

function sanitizeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

// Toast Notifications
function showToast(message, type = 'info') {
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
        <span class="toast-message">${sanitizeHtml(message)}</span>
        <button class="toast-close">&times;</button>
    `;
    
    const closeBtn = toast.querySelector('.toast-close');
    closeBtn.addEventListener('click', () => {
        toast.remove();
    });
    
    elements.toasts.appendChild(toast);
    
    // Auto-remove after 5 seconds
    setTimeout(() => {
        if (toast.parentNode) {
            toast.remove();
        }
    }, 5000);
}

// Theme Management
function initializeTheme() {
    const savedTheme = localStorage.getItem('theme') || 'auto';
    elements.themeSelect.value = savedTheme;
    applyTheme(savedTheme);
}

function applyTheme(theme) {
    const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
    
    if (theme === 'dark' || (theme === 'auto' && prefersDark)) {
        document.documentElement.setAttribute('data-theme', 'dark');
        elements.themeToggle.innerHTML = '<span class="btn-icon">☀️</span>';
    } else {
        document.documentElement.removeAttribute('data-theme');
        elements.themeToggle.innerHTML = '<span class="btn-icon">🌙</span>';
    }
    
    localStorage.setItem('theme', theme);
}

// Navigation
function switchTab(tabName) {
    // Update navigation
    elements.navItems.forEach(item => {
        item.classList.toggle('active', item.dataset.tab === tabName);
    });
    
    // Update content
    elements.tabContents.forEach(content => {
        content.classList.toggle('active', content.id === tabName);
    });
    
    // Load data for the active tab
    if (tabName === 'profiles') {
        loadProfiles();
    } else if (tabName === 'templates') {
        loadTemplates();
    } else if (tabName === 'history') {
        loadHistory();
    }
}

// Profile Management
async function loadProfiles() {
    if (isLoading) return;

    isLoading = true;
    // Show skeleton screen instead of simple loading text
    if (elements.skeletonProfiles) {
        elements.skeletonProfiles.style.display = 'block';
    }
    elements.profilesGrid.style.display = 'none';
    elements.profilesGrid.classList.remove('loaded');
    elements.emptyState.style.display = 'none';

    try {
        const response = await API.getProfiles();
        profiles = response.data || [];

        await updateCurrentProfile();
        renderProfiles(profiles);

        // Add loaded class for fade-in animation
        setTimeout(() => {
            elements.profilesGrid.classList.add('loaded');
        }, 50);

    } catch (error) {
        console.error('Failed to load profiles:', error);
        showToast('Failed to load profiles: ' + error.message, 'error');
    } finally {
        isLoading = false;
        // Hide skeleton screen
        if (elements.skeletonProfiles) {
            elements.skeletonProfiles.style.display = 'none';
        }
    }
}

async function updateCurrentProfile() {
    try {
        const response = await API.getState();
        const currentProfile = response.data.current_profile;
        elements.currentProfileName.textContent = currentProfile || 'None';
        
        // Update dashboard stats
        updateDashboardStats(currentProfile);
    } catch (error) {
        console.error('Failed to get current profile:', error);
        elements.currentProfileName.textContent = 'Unknown';
        updateDashboardStats(null);
    }
}

// Update dashboard statistics
function updateDashboardStats(currentProfile) {
    // Update total profiles count
    elements.totalProfiles.textContent = profiles.length;

    // Update active profile
    elements.activeProfileStat.textContent = currentProfile || 'NONE';

    // Update last used profile with time
    if (profiles.length > 0) {
        const sortedProfiles = [...profiles].sort((a, b) =>
            new Date(b.updated_at) - new Date(a.updated_at)
        );
        const lastUsed = sortedProfiles[0];
        elements.lastUsedStat.textContent = lastUsed ? formatTimeAgo(lastUsed.updated_at) : '--';
    } else {
        elements.lastUsedStat.textContent = '--';
    }

    // Update test success rate (mock data for now)
    const testSuccessRate = calculateTestSuccessRate();
    const testSuccessElement = document.getElementById('testSuccessRate');
    if (testSuccessElement) {
        testSuccessElement.textContent = `${testSuccessRate}%`;
    }

    // Update trend information
    updateTrendInformation(currentProfile);

    // Update health status indicators
    updateHealthStatusIndicators(currentProfile, testSuccessRate);

    // Update system status based on profiles and current state
    if (currentProfile && profiles.length > 0) {
        elements.systemStatus.textContent = 'ACTIVE';
        elements.systemStatus.style.color = 'var(--pixel-success)';
    } else if (profiles.length > 0) {
        elements.systemStatus.textContent = 'READY';
        elements.systemStatus.style.color = 'var(--pixel-accent-blue)';
    } else {
        elements.systemStatus.textContent = 'SETUP';
        elements.systemStatus.style.color = 'var(--pixel-warning)';
    }
}

// Calculate test success rate (mock implementation)
function calculateTestSuccessRate() {
    if (profiles.length === 0) return 0;

    // Mock calculation - in real implementation, this would come from test history
    const baseRate = 85;
    const variance = Math.floor(Math.random() * 20) - 10; // -10 to +10
    return Math.max(0, Math.min(100, baseRate + variance));
}

// Update trend information
function updateTrendInformation(currentProfile) {
    const profilesTrendElement = document.getElementById('profilesTrend');
    const activeTrendElement = document.getElementById('activeTrend');
    const testTrendElement = document.getElementById('testTrend');
    const lastUsedTrendElement = document.getElementById('lastUsedTrend');
    const systemTrendElement = document.getElementById('systemTrend');

    if (profilesTrendElement) {
        const newProfiles = Math.floor(Math.random() * 3);
        profilesTrendElement.textContent = `+${newProfiles} this week`;
    }

    if (activeTrendElement) {
        activeTrendElement.textContent = currentProfile ? 'Currently active' : 'Ready to use';
    }

    if (testTrendElement) {
        testTrendElement.textContent = 'Last 24h';
    }

    if (lastUsedTrendElement) {
        lastUsedTrendElement.textContent = 'Profile activity';
    }

    if (systemTrendElement) {
        systemTrendElement.textContent = currentProfile ? 'All systems go' : 'Awaiting activation';
    }
}

// Update health status indicators
function updateHealthStatusIndicators(currentProfile, testSuccessRate) {
    // Profile count status
    const profilesStatusElement = document.getElementById('profilesStatus');
    if (profilesStatusElement) {
        profilesStatusElement.className = 'stat-status-indicator';
        if (profiles.length >= 3) {
            profilesStatusElement.classList.add('success');
        } else if (profiles.length >= 1) {
            profilesStatusElement.classList.add('warning');
        } else {
            profilesStatusElement.classList.add('danger');
        }
    }

    // Active profile status
    const activeStatusElement = document.getElementById('activeStatus');
    if (activeStatusElement) {
        activeStatusElement.className = 'stat-status-indicator';
        if (currentProfile) {
            activeStatusElement.classList.add('success');
        } else {
            activeStatusElement.classList.add('warning');
        }
    }

    // Test success status
    const testStatusElement = document.getElementById('testStatus');
    if (testStatusElement) {
        testStatusElement.className = 'stat-status-indicator';
        if (testSuccessRate >= 90) {
            testStatusElement.classList.add('success');
        } else if (testSuccessRate >= 70) {
            testStatusElement.classList.add('warning');
        } else {
            testStatusElement.classList.add('danger');
        }
    }

    // Last used status
    const lastUsedStatusElement = document.getElementById('lastUsedStatus');
    if (lastUsedStatusElement) {
        lastUsedStatusElement.className = 'stat-status-indicator';
        if (profiles.length > 0) {
            lastUsedStatusElement.classList.add('success');
        } else {
            lastUsedStatusElement.classList.add('warning');
        }
    }

    // System status indicator
    const systemStatusIndicatorElement = document.getElementById('systemStatusIndicator');
    if (systemStatusIndicatorElement) {
        systemStatusIndicatorElement.className = 'stat-status-indicator';
        if (currentProfile && profiles.length > 0) {
            systemStatusIndicatorElement.classList.add('success');
        } else if (profiles.length > 0) {
            systemStatusIndicatorElement.classList.add('warning');
        } else {
            systemStatusIndicatorElement.classList.add('danger');
        }
    }

    // Update card status colors
    updateCardStatusColors(currentProfile, testSuccessRate);
}

// Update card status colors based on data
function updateCardStatusColors(currentProfile, testSuccessRate) {
    const activeProfileCard = document.getElementById('activeProfileCard');
    const systemStatusCard = document.getElementById('systemStatusCard');

    if (activeProfileCard) {
        activeProfileCard.setAttribute('data-status', currentProfile ? 'success' : 'warning');
    }

    if (systemStatusCard) {
        if (currentProfile && profiles.length > 0) {
            systemStatusCard.setAttribute('data-status', 'success');
        } else if (profiles.length > 0) {
            systemStatusCard.setAttribute('data-status', 'info');
        } else {
            systemStatusCard.setAttribute('data-status', 'warning');
        }
    }

    // Update test success card color
    const testCards = document.querySelectorAll('.stat-card.enhanced[data-status="warning"]');
    testCards.forEach(card => {
        const label = card.querySelector('.stat-label');
        if (label && label.textContent === 'TEST SUCCESS') {
            if (testSuccessRate >= 90) {
                card.setAttribute('data-status', 'success');
            } else if (testSuccessRate >= 70) {
                card.setAttribute('data-status', 'warning');
            } else {
                card.setAttribute('data-status', 'danger');
            }
        }
    });
}

function renderProfiles(profilesToRender) {
    // Apply search filter with enhanced matching
    const filteredProfiles = profilesToRender.filter(profile => {
        const searchTerm = elements.searchInput.value.toLowerCase();
        if (!searchTerm) return true;

        return profile.name.toLowerCase().includes(searchTerm) ||
               (profile.description && profile.description.toLowerCase().includes(searchTerm)) ||
               (profile.config.model && profile.config.model.toLowerCase().includes(searchTerm)) ||
               (profile.tags && profile.tags.some(tag => tag.toLowerCase().includes(searchTerm))) ||
               (profile.config.base_url && profile.config.base_url.toLowerCase().includes(searchTerm)) ||
               (profile.is_current && 'active'.includes(searchTerm)) ||
               (profile.is_current && 'current'.includes(searchTerm));
    });

    // Update dashboard stats whenever profiles are rendered
    updateDashboardStats(elements.currentProfileName.textContent !== 'None' ? elements.currentProfileName.textContent : null);

    // Update search results count
    const searchTerm = elements.searchInput.value;
    if (searchTerm && elements.searchResults) {
        elements.searchResults.style.display = 'block';
        const resultsText = elements.searchResults.querySelector('.search-results-text');
        if (resultsText) {
            resultsText.textContent = `Found ${filteredProfiles.length} of ${profilesToRender.length} profiles`;
        }
    } else if (elements.searchResults) {
        elements.searchResults.style.display = 'none';
    }

    if (filteredProfiles.length === 0) {
        elements.profilesGrid.style.display = 'none';
        elements.emptyState.style.display = 'block';

        // Update empty state message for search results
        const emptyState = elements.emptyState;
        if (elements.searchInput.value) {
            emptyState.innerHTML = `
                <div class="empty-icon">🔍</div>
                <h3>NO PROFILES FOUND</h3>
                <p>No profiles match your search "${sanitizeHtml(elements.searchInput.value)}"</p>
                <button class="btn btn-secondary" onclick="document.getElementById('searchInput').value=''; loadProfiles();">CLEAR SEARCH</button>
            `;
        } else {
            emptyState.innerHTML = `
                <div class="empty-icon">💾</div>
                <h3>NO PROFILES FOUND</h3>
                <p>Create your first profile to get started</p>
                <button class="btn btn-primary" onclick="showCreateModal()">CREATE PROFILE</button>
            `;
        }
        return;
    }

    elements.emptyState.style.display = 'none';
    elements.profilesGrid.style.display = 'grid';

    elements.profilesGrid.innerHTML = filteredProfiles.map(profile => `
        <div class="profile-card ${profile.is_current ? 'active' : ''}" data-profile="${sanitizeHtml(profile.name)}">
            <div class="profile-header">
                <div class="profile-info">
                    <h3>
                        <span class="profile-status ${profile.is_current ? 'active' : ''}"></span>
                        ${sanitizeHtml(profile.name)}
                    </h3>
                    ${profile.description ? `<p class="profile-description">${sanitizeHtml(profile.description)}</p>` : ''}
                </div>
                <div class="profile-menu">
                    <button class="profile-menu-btn" data-profile-name="${sanitizeHtml(profile.name)}">⋮</button>
                </div>
            </div>

            <div class="profile-details">
                <div class="profile-detail">
                    <span class="profile-detail-label">Model:</span>
                    <span class="profile-detail-value">${sanitizeHtml(profile.config.model || 'N/A')}</span>
                </div>
                <div class="profile-detail">
                    <span class="profile-detail-label">Updated:</span>
                    <span class="profile-detail-value">${formatTimeAgo(profile.updated_at)}</span>
                </div>
            </div>

            <div class="profile-actions">
                ${profile.is_current ?
                    '<button class="btn btn-success btn-sm" disabled><span class="btn-icon">✅</span>Active</button>' :
                    `<button class="btn btn-primary btn-sm" onclick="activateProfile('${sanitizeHtml(profile.name)}')"><span class="btn-icon">🔄</span>Use</button>`
                }
                <button class="btn btn-secondary btn-sm" onclick="editProfile('${sanitizeHtml(profile.name)}')">
                    <span class="btn-icon">✏️</span>Edit
                </button>
            </div>
        </div>
    `).join('');
}

async function activateProfile(name) {
    try {
        const saveBtn = event.target;
        const originalText = saveBtn.innerHTML;
        saveBtn.innerHTML = '<span class="btn-spinner">⏳</span>Activating...';
        saveBtn.disabled = true;
        
        await API.activateProfile(name);
        showToast(`Profile "${name}" activated successfully`, 'success');
        await loadProfiles(); // Refresh the list
        
    } catch (error) {
        console.error('Failed to activate profile:', error);
        showToast('Failed to activate profile: ' + error.message, 'error');
    }
}

async function deleteProfile(name) {
    const confirmed = await showConfirm(
        'Delete Profile',
        `Are you sure you want to delete the profile "${name}"? This action cannot be undone.`
    );
    
    if (!confirmed) return;
    
    try {
        await API.deleteProfile(name);
        showToast(`Profile "${name}" deleted successfully`, 'success');
        await loadProfiles(); // Refresh the list
        
    } catch (error) {
        console.error('Failed to delete profile:', error);
        showToast('Failed to delete profile: ' + error.message, 'error');
    }
}

async function testProfile(name) {
    try {
        showToast(`Testing profile "${name}"...`, 'info');
        const response = await API.testProfile(name);
        
        if (response.data.success) {
            showToast(`Profile "${name}" test passed`, 'success');
        } else {
            showToast(`Profile "${name}" test failed`, 'warning');
        }
        
    } catch (error) {
        console.error('Failed to test profile:', error);
        showToast('Failed to test profile: ' + error.message, 'error');
    }
}

// Modal Management
function showCreateModal() {
    currentEditingProfile = null;
    elements.modalTitle.textContent = 'Create Profile';
    elements.saveBtn.querySelector('.btn-text').textContent = 'Create Profile';
    resetForm();
    showModal();
}

async function editProfile(name) {
    try {
        const response = await API.getProfile(name);
        const profile = response.data;
        
        currentEditingProfile = name;
        elements.modalTitle.textContent = 'Edit Profile';
        elements.saveBtn.querySelector('.btn-text').textContent = 'Save Changes';
        
        populateForm(profile);
        showModal();
        
    } catch (error) {
        console.error('Failed to load profile for editing:', error);
        showToast('Failed to load profile: ' + error.message, 'error');
    }
}

function showModal() {
    elements.profileModal.classList.add('active');
    elements.profileName.focus();
}

function hideModal() {
    elements.profileModal.classList.remove('active');
    currentEditingProfile = null;
}

function resetForm() {
    elements.profileForm.reset();
    // Set default values
    elements.baseUrl.value = 'https://api.codex.com/v1';
    elements.model.value = 'gpt-5-medium';
}

function populateForm(profile) {
    const config = profile.config;
    
    // Basic info
    elements.profileName.value = profile.name;
    elements.profileDescription.value = profile.description || '';
    
    // Configuration
    elements.apiKey.value = config.api_key || ''; // Show sanitized API key from backend
    elements.apiKey.placeholder = config.api_key && config.api_key.includes('...') ? 
        'Enter new API key or leave unchanged' : 'Enter API key';
    elements.baseUrl.value = config.base_url || '';
    elements.model.value = config.model || '';
}

async function saveProfile() {
    const form = elements.profileForm;
    if (!form.checkValidity()) {
        form.reportValidity();
        return;
    }
    
    const saveBtn = elements.saveBtn;
    const spinner = saveBtn.querySelector('.btn-spinner');
    const text = saveBtn.querySelector('.btn-text');
    const originalText = text.textContent;
    
    // Show loading state
    spinner.style.display = 'inline';
    text.textContent = 'Saving...';
    saveBtn.disabled = true;
    
    try {
        const profileData = {
            name: elements.profileName.value,
            description: elements.profileDescription.value,
            config: {
                api_key: elements.apiKey.value,
                base_url: elements.baseUrl.value,
                model: elements.model.value
            }
        };
        
        if (currentEditingProfile) {
            await API.updateProfile(currentEditingProfile, profileData);
            showToast('Profile updated successfully', 'success');
        } else {
            await API.createProfile(profileData);
            showToast('Profile created successfully', 'success');
        }
        
        hideModal();
        await loadProfiles();
        
    } catch (error) {
        console.error('Failed to save profile:', error);
        showToast('Failed to save profile: ' + error.message, 'error');
    } finally {
        // Reset loading state
        spinner.style.display = 'none';
        text.textContent = originalText;
        saveBtn.disabled = false;
    }
}

// Template Functions
async function loadTemplates() {
    if (isLoading) return;

    isLoading = true;
    // Show skeleton screen instead of simple loading text
    if (elements.skeletonTemplates) {
        elements.skeletonTemplates.style.display = 'block';
    }
    elements.templatesGrid.style.display = 'none';
    elements.templatesGrid.classList.remove('loaded');
    elements.emptyTemplatesState.style.display = 'none';

    try {
        const response = await API.getTemplates();
        templates = response.data;
        renderTemplates(templates);
        updateTemplateStats();

        // Add loaded class for fade-in animation
        setTimeout(() => {
            elements.templatesGrid.classList.add('loaded');
        }, 50);
    } catch (error) {
        console.error('Failed to load templates:', error);
        showToast('Failed to load templates', 'error');
    } finally {
        isLoading = false;
        // Hide skeleton screen
        if (elements.skeletonTemplates) {
            elements.skeletonTemplates.style.display = 'none';
        }
    }
}

function updateTemplateStats() {
    const builtinCount = templates.filter(t => t.is_builtin).length;
    const customCount = templates.filter(t => !t.is_builtin).length;

    elements.totalTemplates.textContent = templates.length;
    elements.builtinTemplatesStat.textContent = builtinCount;
    elements.customTemplatesStat.textContent = customCount;
    elements.templatesStatus.textContent = 'READY';
}

function renderTemplates(templatesToRender) {
    // Apply search filter
    const filteredTemplates = templatesToRender.filter(template => {
        const searchTerm = elements.searchTemplatesInput.value.toLowerCase();
        if (!searchTerm) return true;

        return template.name.toLowerCase().includes(searchTerm) ||
               (template.description && template.description.toLowerCase().includes(searchTerm)) ||
               (template.config.model && template.config.model.toLowerCase().includes(searchTerm)) ||
               (template.is_builtin && 'builtin'.includes(searchTerm)) ||
               (!template.is_builtin && 'custom'.includes(searchTerm));
    });

    // Update search results count
    const templateSearchTerm = elements.searchTemplatesInput.value;
    if (templateSearchTerm && elements.searchTemplatesResults) {
        elements.searchTemplatesResults.style.display = 'block';
        const resultsText = elements.searchTemplatesResults.querySelector('.search-results-text');
        if (resultsText) {
            resultsText.textContent = `Found ${filteredTemplates.length} of ${templatesToRender.length} templates`;
        }
    } else if (elements.searchTemplatesResults) {
        elements.searchTemplatesResults.style.display = 'none';
    }

    if (filteredTemplates.length === 0) {
        elements.templatesGrid.style.display = 'none';
        elements.emptyTemplatesState.style.display = 'block';

        // Update empty state message for search results
        const emptyState = elements.emptyTemplatesState;
        if (elements.searchTemplatesInput.value) {
            emptyState.innerHTML = `
                <div class="empty-icon">🔍</div>
                <h3>NO TEMPLATES FOUND</h3>
                <p>No templates match your search "${sanitizeHtml(elements.searchTemplatesInput.value)}"</p>
                <button class="btn btn-secondary" onclick="document.getElementById('searchTemplatesInput').value=''; loadTemplates();">CLEAR SEARCH</button>
            `;
        } else {
            emptyState.innerHTML = `
                <div class="empty-icon">📋</div>
                <h3>NO TEMPLATES FOUND</h3>
                <p>Create your first template to get started</p>
                <button class="btn btn-primary" onclick="showCreateTemplateModal()">CREATE TEMPLATE</button>
            `;
        }
        return;
    }

    elements.templatesGrid.style.display = 'grid';
    elements.emptyTemplatesState.style.display = 'none';

    const html = filteredTemplates.map(template => `
        <div class="profile-card ${template.is_builtin ? 'builtin' : ''}" data-template="${sanitizeHtml(template.name)}">
            <div class="profile-header">
                <div class="profile-info">
                    <h3 class="profile-name">
                        ${template.is_builtin ? '🏭 ' : '🔧 '}${sanitizeHtml(template.name)}
                    </h3>
                    ${template.description ? `<p class="profile-description">${sanitizeHtml(template.description)}</p>` : ''}
                </div>
                <div class="profile-menu">
                    <button class="profile-menu-btn" data-template-name="${sanitizeHtml(template.name)}">⋮</button>
                </div>
            </div>

            <div class="profile-details">
                <div class="profile-detail">
                    <span class="profile-detail-label">Model:</span>
                    <span class="profile-detail-value">${sanitizeHtml(template.config.model || 'N/A')}</span>
                </div>
                <div class="profile-detail">
                    <span class="profile-detail-label">Type:</span>
                    <span class="profile-detail-value">${template.is_builtin ? 'Builtin' : 'Custom'}</span>
                </div>
            </div>

            <div class="profile-actions">
                <button class="btn btn-primary btn-sm" onclick="createProfileFromTemplate('${sanitizeHtml(template.name)}')">
                    <span class="btn-icon">💾</span>Create Profile
                </button>
                <button class="btn btn-secondary btn-sm" onclick="editTemplate('${sanitizeHtml(template.name)}')">
                    <span class="btn-icon">✏️</span>Edit
                </button>
            </div>
        </div>
    `).join('');

    elements.templatesGrid.innerHTML = html;
}

async function createProfileFromTemplate(templateName) {
    try {
        const templateResponse = await API.getTemplate(templateName);
        const template = templateResponse.data;
        
        // Populate profile form with template data
        elements.profileName.value = '';
        elements.profileDescription.value = template.description || '';
        elements.apiKey.value = '';
        elements.baseUrl.value = template.config.base_url || '';
        elements.model.value = template.config.model || '';
        
        // Set modal for creating profile
        currentEditingProfile = null;
        elements.modalTitle.textContent = `📝 CREATE PROFILE FROM ${template.name.toUpperCase()}`;
        showModal();
    } catch (error) {
        console.error('Failed to load template:', error);
        showToast(`Failed to load template: ${error.message}`, 'error');
    }
}

async function deleteTemplate(name) {
    const confirmed = await showConfirm('Delete Template', `Are you sure you want to delete template "${name}"?`);
    if (!confirmed) return;

    try {
        await API.deleteTemplate(name);
        showToast('Template deleted successfully', 'success');
        await loadTemplates();
    } catch (error) {
        console.error('Failed to delete template:', error);
        showToast(`Failed to delete template: ${error.message}`, 'error');
    }
}

function showCreateTemplateModal() {
    currentEditingTemplate = null;
    elements.templateModalTitle.textContent = '📝 CREATE TEMPLATE';
    resetTemplateForm();
    showTemplateModal();
}

async function editTemplate(name) {
    try {
        const response = await API.getTemplate(name);
        const template = response.data;
        
        currentEditingTemplate = template;
        elements.templateModalTitle.textContent = `✏️ EDIT TEMPLATE: ${template.name.toUpperCase()}`;
        populateTemplateForm(template);
        showTemplateModal();
    } catch (error) {
        console.error('Failed to load template:', error);
        showToast(`Failed to load template: ${error.message}`, 'error');
    }
}

function showTemplateModal() {
    elements.templateModal.classList.add('active');
}

function hideTemplateModal() {
    elements.templateModal.classList.remove('active');
    currentEditingTemplate = null;
}

function resetTemplateForm() {
    elements.templateName.value = '';
    elements.templateDescription.value = '';
    elements.templateApiKey.value = '';
    elements.templateBaseUrl.value = 'https://api.openai.com/v1';
    elements.templateModel.value = 'gpt-5-high';
}

function populateTemplateForm(template) {
    elements.templateName.value = template.name;
    elements.templateDescription.value = template.description || '';
    elements.templateApiKey.value = template.config.api_key || '';
    elements.templateBaseUrl.value = template.config.base_url || '';
    elements.templateModel.value = template.config.model || '';
}

async function saveTemplate() {
    const saveBtn = elements.templateSaveBtn;
    const text = saveBtn.querySelector('.btn-text');
    const spinner = saveBtn.querySelector('.btn-spinner');
    const originalText = text.textContent;

    try {
        saveBtn.disabled = true;
        spinner.style.display = 'inline-block';
        text.textContent = currentEditingTemplate ? 'Updating...' : 'Creating...';

        const templateData = {
            name: elements.templateName.value.trim(),
            description: elements.templateDescription.value.trim(),
            config: {
                api_key: elements.templateApiKey.value.trim(),
                base_url: elements.templateBaseUrl.value.trim(),
                model: elements.templateModel.value,
                model_reasoning_effort: 'high',
                disable_response_storage: true
            }
        };

        if (currentEditingTemplate) {
            await API.updateTemplate(currentEditingTemplate.name, templateData);
            showToast('Template updated successfully', 'success');
        } else {
            await API.createTemplate(templateData);
            showToast('Template created successfully', 'success');
        }

        hideTemplateModal();
        await loadTemplates();

    } catch (error) {
        console.error('Failed to save template:', error);
        showToast(`Failed to save template: ${error.message}`, 'error');
    } finally {
        spinner.style.display = 'none';
        text.textContent = originalText;
        saveBtn.disabled = false;
    }
}

// Confirmation Modal
function showConfirm(title, message) {
    return new Promise((resolve) => {
        elements.confirmTitle.textContent = title;
        elements.confirmMessage.textContent = message;
        elements.confirmModal.classList.add('active');
        
        const handleConfirm = () => {
            cleanup();
            resolve(true);
        };
        
        const handleCancel = () => {
            cleanup();
            resolve(false);
        };
        
        const cleanup = () => {
            elements.confirmModal.classList.remove('active');
            elements.confirmOk.removeEventListener('click', handleConfirm);
            elements.confirmCancel.removeEventListener('click', handleCancel);
        };
        
        elements.confirmOk.addEventListener('click', handleConfirm);
        elements.confirmCancel.addEventListener('click', handleCancel);
    });
}

// History Management
async function loadHistory() {
    // Show skeleton screen instead of simple loading text
    if (elements.skeletonHistory) {
        elements.skeletonHistory.style.display = 'block';
    }
    elements.historyList.innerHTML = '';
    elements.historyList.classList.remove('loaded');

    try {
        const response = await API.getHistory();
        const history = response.data || [];

        if (history.length === 0) {
            elements.historyList.innerHTML = '<div class="empty-state">No history found</div>';
        } else {
            elements.historyList.innerHTML = history.map(entry => `
                <div class="history-item">
                    <div class="history-info">
                        <div class="history-action">${sanitizeHtml(entry.action)}</div>
                        <div class="history-details">${sanitizeHtml(entry.details)}</div>
                    </div>
                    <div class="history-timestamp">${formatTimeAgo(entry.timestamp)}</div>
                </div>
            `).join('');
        }

        // Add loaded class for fade-in animation
        setTimeout(() => {
            elements.historyList.classList.add('loaded');
        }, 50);

    } catch (error) {
        console.error('Failed to load history:', error);
        elements.historyList.innerHTML = '<div class="empty-state">Failed to load history</div>';
    } finally {
        // Hide skeleton screen
        if (elements.skeletonHistory) {
            elements.skeletonHistory.style.display = 'none';
        }
    }
}

// Dashboard Charts Functions
function initializeCharts() {
    // Check if Chart.js is loaded
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js not loaded, skipping chart initialization');
        return;
    }

    try {
        initializeUsageChart();
        initializeResponseTimeChart();
    } catch (error) {
        console.error('Failed to initialize charts:', error);
    }
}

function initializeUsageChart() {
    const ctx = document.getElementById('usageChart');
    if (!ctx) {
        console.warn('Usage chart canvas not found');
        return;
    }

    usageChart = new Chart(ctx, {
        type: 'bar',
        data: {
            labels: [],
            datasets: [{
                label: 'Usage Count',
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
                borderWidth: 2,
                borderRadius: 4,
                borderSkipped: false
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    display: false
                },
                tooltip: {
                    backgroundColor: 'rgba(45, 41, 38, 0.9)',
                    titleColor: '#f8f4f0',
                    bodyColor: '#f8f4f0',
                    borderColor: '#6b6460',
                    borderWidth: 1,
                    cornerRadius: 8,
                    titleFont: {
                        family: 'Press Start 2P',
                        size: 10
                    },
                    bodyFont: {
                        family: 'Press Start 2P',
                        size: 8
                    }
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    ticks: {
                        color: '#6b6460',
                        font: {
                            family: 'Press Start 2P',
                            size: 8
                        }
                    },
                    grid: {
                        color: 'rgba(107, 100, 96, 0.2)'
                    }
                },
                x: {
                    ticks: {
                        color: '#6b6460',
                        font: {
                            family: 'Press Start 2P',
                            size: 8
                        },
                        maxRotation: 0
                    },
                    grid: {
                        display: false
                    }
                }
            }
        }
    });
}

function initializeResponseTimeChart() {
    const ctx = document.getElementById('responseTimeChart');
    if (!ctx) {
        console.warn('Response time chart canvas not found');
        return;
    }

    responseTimeChart = new Chart(ctx, {
        type: 'doughnut',
        data: {
            labels: ['Fast (<200ms)', 'Medium (200-500ms)', 'Slow (>500ms)'],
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
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    display: false
                },
                tooltip: {
                    backgroundColor: 'rgba(45, 41, 38, 0.9)',
                    titleColor: '#f8f4f0',
                    bodyColor: '#f8f4f0',
                    borderColor: '#6b6460',
                    borderWidth: 1,
                    cornerRadius: 8,
                    titleFont: {
                        family: 'Press Start 2P',
                        size: 10
                    },
                    bodyFont: {
                        family: 'Press Start 2P',
                        size: 8
                    },
                    callbacks: {
                        label: function(context) {
                            return context.label + ': ' + context.parsed + '%';
                        }
                    }
                }
            },
            cutout: '60%'
        }
    });
}

function updateUsageChart(profileUsage) {
    if (!usageChart) {
        console.warn('Usage chart not initialized');
        return;
    }

    const sortedProfiles = profileUsage
        .sort((a, b) => b.count - a.count)
        .slice(0, 6); // Show top 6 profiles

    usageChart.data.labels = sortedProfiles.map(p => p.name);
    usageChart.data.datasets[0].data = sortedProfiles.map(p => p.count);
    usageChart.update();
}

function updateResponseTimeChart(responseData) {
    if (!responseTimeChart) {
        console.warn('Response time chart not initialized');
        return;
    }

    responseTimeChart.data.datasets[0].data = [
        responseData.fast || 0,
        responseData.medium || 0,
        responseData.slow || 0
    ];
    responseTimeChart.update();
}

// Chart period controls
function setupChartControls() {
    const chartBtns = document.querySelectorAll('.chart-btn');
    chartBtns.forEach(btn => {
        btn.addEventListener('click', () => {
            // Remove active class from all buttons
            chartBtns.forEach(b => b.classList.remove('active'));
            // Add active class to clicked button
            btn.classList.add('active');

            const period = btn.dataset.period;
            loadDashboardData(period);
        });
    });
}

// Load dashboard data
async function loadDashboardData(period = '7d') {
    try {
        // Use real API endpoint
        const response = await API.request(`/api/dashboard?period=${period}`);

        if (response.success && response.data) {
            updateUsageChart(response.data.usage);
            updateResponseTimeChart(response.data.response_times);

            // Update additional dashboard metrics
            updateDashboardMetrics(response.data);
        } else {
            // Fallback to mock data if API fails
            console.warn('Dashboard API failed, using mock data');
            const mockData = generateMockDashboardData(period);
            updateUsageChart(mockData.usage);
            updateResponseTimeChart(mockData.responseTimes);
        }

    } catch (error) {
        console.error('Failed to load dashboard data:', error);
        // Fallback to mock data
        const mockData = generateMockDashboardData(period);
        updateUsageChart(mockData.usage);
        updateResponseTimeChart(mockData.responseTimes);
    }
}

// Update additional dashboard metrics from API
function updateDashboardMetrics(data) {
    // Update test success rate with real data
    const testSuccessElement = document.getElementById('testSuccessRate');
    if (testSuccessElement && data.test_success !== undefined) {
        testSuccessElement.textContent = `${data.test_success}%`;
    }

    // Update trend information with real data
    const profilesTrendElement = document.getElementById('profilesTrend');
    if (profilesTrendElement && data.trends) {
        const newProfiles = data.trends.new_this_week || 0;
        profilesTrendElement.textContent = `+${newProfiles} this week`;
    }

    const testTrendElement = document.getElementById('testTrend');
    if (testTrendElement && data.total_tests !== undefined) {
        testTrendElement.textContent = `${data.total_tests} tests in ${data.period}`;
    }

    // Update health status indicators with real metrics
    if (data.test_success !== undefined) {
        updateHealthStatusIndicators(
            document.getElementById('currentProfileName').textContent !== 'None'
                ? document.getElementById('currentProfileName').textContent
                : null,
            data.test_success
        );
    }
}

// Generate mock data for demonstration
function generateMockDashboardData(period) {
    const profileNames = profiles.map(p => p.name).slice(0, 6);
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

// Event Listeners
document.addEventListener('DOMContentLoaded', async function() {
    // Initialize CSRF token
    csrfToken = await API.getCSRFToken();

    // Initialize theme
    initializeTheme();

    // Initialize charts
    initializeCharts();
    setupChartControls();

    // Navigation
    elements.navItems.forEach(item => {
        item.addEventListener('click', () => {
            switchTab(item.dataset.tab);
        });
    });

    // Header buttons
    elements.refreshBtn.addEventListener('click', () => {
        const activeTab = document.querySelector('.tab-content.active').id;
        if (activeTab === 'profiles') {
            loadProfiles();
            loadDashboardData(); // Refresh dashboard data
        } else if (activeTab === 'templates') {
            loadTemplates();
        } else if (activeTab === 'history') {
            loadHistory();
        }
    });
    
    elements.themeToggle.addEventListener('click', () => {
        const currentTheme = localStorage.getItem('theme') || 'auto';
        const newTheme = currentTheme === 'dark' ? 'light' : 'dark';
        applyTheme(newTheme);
    });
    
    // Profile management
    elements.newProfileBtn.addEventListener('click', showCreateModal);
    elements.searchInput.addEventListener('input', () => renderProfiles(profiles));
    
    // Template management
    elements.newTemplateBtn.addEventListener('click', showCreateTemplateModal);
    elements.searchTemplatesInput.addEventListener('input', () => renderTemplates(templates));
    
    // Profile Modal controls
    elements.modalClose.addEventListener('click', hideModal);
    elements.cancelBtn.addEventListener('click', hideModal);
    elements.saveBtn.addEventListener('click', saveProfile);
    
    // Template Modal controls
    elements.templateModalClose.addEventListener('click', hideTemplateModal);
    elements.templateCancelBtn.addEventListener('click', hideTemplateModal);
    elements.templateSaveBtn.addEventListener('click', saveTemplate);
    
    // API key toggle
    elements.toggleApiKey.addEventListener('click', () => {
        const input = elements.apiKey;
        if (input.type === 'password') {
            input.type = 'text';
            elements.toggleApiKey.textContent = '🙈';
        } else {
            input.type = 'password';
            elements.toggleApiKey.textContent = '👁️';
        }
    });
    
    // Template API key toggle
    elements.toggleTemplateApiKey.addEventListener('click', () => {
        const input = elements.templateApiKey;
        if (input.type === 'password') {
            input.type = 'text';
            elements.toggleTemplateApiKey.textContent = '🙈';
        } else {
            input.type = 'password';
            elements.toggleTemplateApiKey.textContent = '👁️';
        }
    });
    
    // Event delegation for profile and template menu buttons
    document.addEventListener('click', (e) => {
        if (e.target.matches('.profile-menu-btn')) {
            const profileName = e.target.getAttribute('data-profile-name');
            const templateName = e.target.getAttribute('data-template-name');
            
            if (profileName) {
                showProfileMenu(e, profileName);
            } else if (templateName) {
                showTemplateMenu(e, templateName);
            }
        }
    });
    
    // Settings
    elements.themeSelect.addEventListener('change', (e) => {
        applyTheme(e.target.value);
    });
    
    // Close modals on backdrop click
    elements.profileModal.addEventListener('click', (e) => {
        if (e.target === elements.profileModal) {
            hideModal();
        }
    });
    
    elements.templateModal.addEventListener('click', (e) => {
        if (e.target === elements.templateModal) {
            hideTemplateModal();
        }
    });
    
    elements.confirmModal.addEventListener('click', (e) => {
        if (e.target === elements.confirmModal) {
            elements.confirmModal.classList.remove('active');
        }
    });
    
    // Auto-refresh
    setInterval(() => {
        if (elements.autoRefresh.checked) {
            updateCurrentProfile();
        }
    }, 30000); // Every 30 seconds
    
    // Initial load
    switchTab('profiles');

    // Load initial dashboard data
    setTimeout(() => {
        loadDashboardData();
    }, 500); // Small delay to ensure profiles are loaded first
});

// Global functions for inline event handlers
window.activateProfile = activateProfile;
window.editProfile = editProfile;
window.deleteProfile = deleteProfile;
window.testProfile = testProfile;
window.showCreateModal = showCreateModal;

// Template global functions
window.createProfileFromTemplate = createProfileFromTemplate;
window.editTemplate = editTemplate;
window.deleteTemplate = deleteTemplate;
window.showCreateTemplateModal = showCreateTemplateModal;

// Profile and Template Menu Functions
function showProfileMenu(event, profileName) {
    event.preventDefault();
    event.stopPropagation();
    
    // Create context menu
    const existingMenu = document.querySelector('.context-menu');
    if (existingMenu) existingMenu.remove();
    
    const menu = document.createElement('div');
    menu.className = 'context-menu';
    menu.innerHTML = `
        <div class="context-menu-item" onclick="testProfile('${profileName}'); window.removeContextMenu();">
            <span class="context-menu-icon">🧪</span>
            Test Profile
        </div>
        <div class="context-menu-item danger" onclick="deleteProfile('${profileName}'); window.removeContextMenu();">
            <span class="context-menu-icon">🗑️</span>
            Delete Profile
        </div>
    `;
    
    // Position menu
    menu.style.position = 'fixed';
    menu.style.left = event.clientX + 'px';
    menu.style.top = event.clientY + 'px';
    menu.style.zIndex = '1000';
    
    document.body.appendChild(menu);
    
    // Auto-close menu after 3 seconds for better UX
    const autoCloseTimer = setTimeout(() => {
        window.removeContextMenu();
    }, 3000);
    
    // Close menu on click outside or when clicking menu items
    menu.addEventListener('click', (e) => {
        clearTimeout(autoCloseTimer);
        if (e.target.closest('.context-menu-item')) {
            // If clicking a menu item, let the onclick handler run first
            setTimeout(() => window.removeContextMenu(), 10);
        }
    });
    
    // Close menu on click outside
    setTimeout(() => {
        document.addEventListener('click', (e) => {
            clearTimeout(autoCloseTimer);
            window.removeContextMenu();
        }, { once: true });
    }, 0);
}

function showTemplateMenu(event, templateName) {
    event.preventDefault();
    event.stopPropagation();
    
    const template = templates.find(t => t.name === templateName);
    
    // Create context menu
    const existingMenu = document.querySelector('.context-menu');
    if (existingMenu) existingMenu.remove();
    
    const menu = document.createElement('div');
    menu.className = 'context-menu';
    
    if (template && template.is_builtin) {
        // For builtin templates, only allow creating profiles
        menu.innerHTML = `
            <div class="context-menu-item" onclick="createProfileFromTemplate('${templateName}'); window.removeContextMenu();">
                <span class="context-menu-icon">💾</span>
                Create Profile
            </div>
        `;
    } else {
        // For custom templates, allow edit and delete
        menu.innerHTML = `
            <div class="context-menu-item" onclick="editTemplate('${templateName}'); window.removeContextMenu();">
                <span class="context-menu-icon">✏️</span>
                Edit Template
            </div>
            <div class="context-menu-item" onclick="createProfileFromTemplate('${templateName}'); window.removeContextMenu();">
                <span class="context-menu-icon">💾</span>
                Create Profile
            </div>
            <div class="context-menu-item danger" onclick="deleteTemplate('${templateName}'); window.removeContextMenu();">
                <span class="context-menu-icon">🗑️</span>
                Delete Template
            </div>
        `;
    }
    
    // Position menu
    menu.style.position = 'fixed';
    menu.style.left = event.clientX + 'px';
    menu.style.top = event.clientY + 'px';
    menu.style.zIndex = '1000';
    
    document.body.appendChild(menu);
    
    // Auto-close menu after 3 seconds for better UX
    const autoCloseTimer = setTimeout(() => {
        window.removeContextMenu();
    }, 3000);
    
    // Close menu on click outside or when clicking menu items
    menu.addEventListener('click', (e) => {
        clearTimeout(autoCloseTimer);
        if (e.target.closest('.context-menu-item')) {
            // If clicking a menu item, let the onclick handler run first
            setTimeout(() => window.removeContextMenu(), 10);
        }
    });
    
    // Close menu on click outside
    setTimeout(() => {
        document.addEventListener('click', (e) => {
            clearTimeout(autoCloseTimer);
            window.removeContextMenu();
        }, { once: true });
    }, 0);
}

window.removeContextMenu = function() {
    const menu = document.querySelector('.context-menu');
    if (menu) menu.remove();
};

// ========================================
// IMPORT/EXPORT FUNCTIONALITY
// ========================================

// Import Modal Management
function showImportModal() {
    const modal = document.getElementById('importModal');
    const dropZone = document.getElementById('importDropZone');
    const progress = document.getElementById('importProgress');

    // Reset modal state
    dropZone.style.display = 'block';
    progress.style.display = 'none';

    modal.classList.add('active');
}

function hideImportModal() {
    const modal = document.getElementById('importModal');
    modal.classList.remove('active');
}

// Drag and Drop Functionality
function setupImportDragDrop() {
    const dropZone = document.getElementById('importDropZone');
    const overlay = document.getElementById('dropZoneOverlay');
    const fileInput = document.getElementById('fileInput');

    // Prevent default drag behaviors
    ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(eventName => {
        dropZone.addEventListener(eventName, preventDefaults, false);
        document.body.addEventListener(eventName, preventDefaults, false);
    });

    function preventDefaults(e) {
        e.preventDefault();
        e.stopPropagation();
    }

    // Highlight drop zone when dragging over it
    ['dragenter', 'dragover'].forEach(eventName => {
        dropZone.addEventListener(eventName, () => {
            overlay.style.display = 'flex';
        }, false);
    });

    ['dragleave', 'drop'].forEach(eventName => {
        dropZone.addEventListener(eventName, () => {
            overlay.style.display = 'none';
        }, false);
    });

    // Handle dropped files
    dropZone.addEventListener('drop', (e) => {
        const files = e.dataTransfer.files;
        if (files.length > 0) {
            handleFileUpload(files[0]);
        }
    }, false);

    // File input button
    document.getElementById('selectFileBtn').addEventListener('click', () => {
        fileInput.click();
    });

    fileInput.addEventListener('change', (e) => {
        if (e.target.files.length > 0) {
            handleFileUpload(e.target.files[0]);
        }
    });
}

// Handle file upload
async function handleFileUpload(file) {
    // Validate file type
    if (!file.name.endsWith('.cxs')) {
        showToast('Invalid file type. Please select a .cxs file.', 'error');
        return;
    }

    // Show progress
    const dropZone = document.getElementById('importDropZone');
    const progress = document.getElementById('importProgress');
    const progressText = document.getElementById('importProgressText');
    const progressFill = document.getElementById('importProgressFill');

    dropZone.style.display = 'none';
    progress.style.display = 'block';
    progressText.textContent = 'Uploading...';
    progressFill.style.width = '30%';

    try {
        // Create form data
        const formData = new FormData();
        formData.append('file', file);

        progressText.textContent = 'Processing...';
        progressFill.style.width = '60%';

        // Upload file
        const response = await fetch('/api/import', {
            method: 'POST',
            headers: {
                'X-CSRF-Token': csrfToken
            },
            body: formData
        });

        progressFill.style.width = '90%';

        if (!response.ok) {
            const errorData = await response.json();
            throw new Error(errorData.error || 'Import failed');
        }

        const data = await response.json();

        progressText.textContent = 'Complete!';
        progressFill.style.width = '100%';

        // Show success message
        let message = `Profile "${data.data.profile_name}" imported successfully`;
        if (data.data.renamed) {
            message += ` (renamed from "${data.data.original_name}")`;
        }

        showToast(message, 'success');

        // Close modal and refresh profiles
        setTimeout(() => {
            hideImportModal();
            loadProfiles();
        }, 1000);

    } catch (error) {
        console.error('Import failed:', error);
        progressText.textContent = 'Import failed';
        progressFill.style.width = '0%';
        showToast('Failed to import profile: ' + error.message, 'error');

        // Reset after delay
        setTimeout(() => {
            dropZone.style.display = 'block';
            progress.style.display = 'none';
        }, 2000);
    }
}

// Batch Export Modal Management
function showBatchExportModal() {
    const modal = document.getElementById('batchExportModal');
    const profilesList = document.getElementById('exportProfilesList');

    // Populate profiles list
    profilesList.innerHTML = profiles.map(profile => `
        <label class="export-profile-item">
            <input type="checkbox"
                   class="export-profile-checkbox"
                   value="${sanitizeHtml(profile.name)}"
                   ${profile.is_current ? 'checked' : ''}>
            <span class="export-profile-name">
                ${profile.is_current ? '⚡ ' : ''}${sanitizeHtml(profile.name)}
            </span>
            <span class="export-profile-model">${sanitizeHtml(profile.config.model || 'N/A')}</span>
        </label>
    `).join('');

    // Reset checkboxes
    document.getElementById('selectAllProfiles').checked = false;
    document.getElementById('includeSecrets').checked = false;

    modal.classList.add('active');
}

function hideBatchExportModal() {
    const modal = document.getElementById('batchExportModal');
    modal.classList.remove('active');
}

// Setup batch export controls
function setupBatchExportControls() {
    const selectAllCheckbox = document.getElementById('selectAllProfiles');
    const exportBtn = document.getElementById('batchExportConfirmBtn');
    const cancelBtn = document.getElementById('batchExportCancelBtn');

    // Select all functionality
    selectAllCheckbox.addEventListener('change', (e) => {
        const checkboxes = document.querySelectorAll('.export-profile-checkbox');
        checkboxes.forEach(cb => cb.checked = e.target.checked);
    });

    // Export button
    exportBtn.addEventListener('click', handleBatchExport);

    // Cancel button
    cancelBtn.addEventListener('click', hideBatchExportModal);
}

// Handle batch export
async function handleBatchExport() {
    const selectedCheckboxes = document.querySelectorAll('.export-profile-checkbox:checked');
    const includeSecrets = document.getElementById('includeSecrets').checked;
    const exportBtn = document.getElementById('batchExportConfirmBtn');
    const spinner = exportBtn.querySelector('.btn-spinner');
    const text = exportBtn.querySelector('.btn-text');

    if (selectedCheckboxes.length === 0) {
        showToast('Please select at least one profile to export', 'warning');
        return;
    }

    // Show loading state
    spinner.style.display = 'inline-block';
    text.textContent = 'Exporting...';
    exportBtn.disabled = true;

    try {
        const profileNames = Array.from(selectedCheckboxes).map(cb => cb.value);

        // Export each profile
        for (let i = 0; i < profileNames.length; i++) {
            const profileName = profileNames[i];
            text.textContent = `Exporting ${i + 1}/${profileNames.length}`;

            // Construct download URL with secrets parameter
            const url = `/api/export/${encodeURIComponent(profileName)}?include_secrets=${includeSecrets}`;

            // Create a temporary link to trigger download
            const link = document.createElement('a');
            link.href = url;
            link.download = `${profileName}.cxs`;
            document.body.appendChild(link);
            link.click();
            document.body.removeChild(link);

            // Small delay between downloads to avoid browser blocking
            if (i < profileNames.length - 1) {
                await new Promise(resolve => setTimeout(resolve, 500));
            }
        }

        showToast(`Successfully exported ${profileNames.length} profile(s)`, 'success');

        // Close modal
        setTimeout(() => {
            hideBatchExportModal();
        }, 500);

    } catch (error) {
        console.error('Export failed:', error);
        showToast('Failed to export profiles: ' + error.message, 'error');
    } finally {
        // Reset loading state
        spinner.style.display = 'none';
        text.textContent = 'EXPORT SELECTED';
        exportBtn.disabled = false;
    }
}

// Single profile export (for context menu)
async function exportProfile(name) {
    try {
        const response = await showExportOptionsDialog(name);
        if (!response) return;

        const includeSecrets = response.includeSecrets;
        const url = `/api/export/${encodeURIComponent(name)}?include_secrets=${includeSecrets}`;

        // Trigger download
        const link = document.createElement('a');
        link.href = url;
        link.download = `${name}.cxs`;
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);

        showToast(`Profile "${name}" exported successfully`, 'success');

    } catch (error) {
        console.error('Export failed:', error);
        showToast('Failed to export profile: ' + error.message, 'error');
    }
}

// Show export options dialog
function showExportOptionsDialog(profileName) {
    return new Promise((resolve) => {
        const modal = document.createElement('div');
        modal.className = 'modal active';
        modal.innerHTML = `
            <div class="modal-content modal-small">
                <div class="modal-header">
                    <h3>📤 EXPORT PROFILE</h3>
                </div>
                <div class="modal-body">
                    <p>Export profile: <strong>${sanitizeHtml(profileName)}</strong></p>
                    <div class="export-setting" style="margin-top: 16px;">
                        <label class="export-label">
                            <input type="checkbox" id="singleExportSecrets" class="export-checkbox">
                            <span class="export-label-text">
                                🔐 INCLUDE API KEYS & SECRETS
                                <small class="export-hint">Warning: Only enable if sharing with trusted parties</small>
                            </span>
                        </label>
                    </div>
                </div>
                <div class="modal-footer">
                    <button type="button" class="btn btn-secondary" id="exportDialogCancel">CANCEL</button>
                    <button type="button" class="btn btn-primary" id="exportDialogConfirm">EXPORT</button>
                </div>
            </div>
        `;

        document.body.appendChild(modal);

        const cleanup = () => {
            modal.remove();
        };

        modal.querySelector('#exportDialogCancel').addEventListener('click', () => {
            cleanup();
            resolve(null);
        });

        modal.querySelector('#exportDialogConfirm').addEventListener('click', () => {
            const includeSecrets = document.getElementById('singleExportSecrets').checked;
            cleanup();
            resolve({ includeSecrets });
        });

        // Close on backdrop click
        modal.addEventListener('click', (e) => {
            if (e.target === modal) {
                cleanup();
                resolve(null);
            }
        });
    });
}

// Initialize import/export functionality
document.addEventListener('DOMContentLoaded', () => {
    // Get buttons
    const importBtn = document.getElementById('importBtn');
    const batchExportBtn = document.getElementById('batchExportBtn');
    const importModalClose = document.getElementById('importModalClose');
    const batchExportModalClose = document.getElementById('batchExportModalClose');
    const importModal = document.getElementById('importModal');
    const batchExportModal = document.getElementById('batchExportModal');

    // Setup event listeners
    if (importBtn) {
        importBtn.addEventListener('click', showImportModal);
    }

    if (batchExportBtn) {
        batchExportBtn.addEventListener('click', showBatchExportModal);
    }

    if (importModalClose) {
        importModalClose.addEventListener('click', hideImportModal);
    }

    if (batchExportModalClose) {
        batchExportModalClose.addEventListener('click', hideBatchExportModal);
    }

    // Close modals on backdrop click
    if (importModal) {
        importModal.addEventListener('click', (e) => {
            if (e.target === importModal) {
                hideImportModal();
            }
        });
    }

    if (batchExportModal) {
        batchExportModal.addEventListener('click', (e) => {
            if (e.target === batchExportModal) {
                hideBatchExportModal();
            }
        });
    }

    // Setup drag and drop
    setupImportDragDrop();

    // Setup batch export controls
    setupBatchExportControls();
});

// Export global functions
window.exportProfile = exportProfile;