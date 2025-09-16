// Application State
let currentEditingProfile = null;
let profiles = [];
let isLoading = false;
let csrfToken = null;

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
    
    // Profiles tab
    searchInput: document.getElementById('searchInput'),
    newProfileBtn: document.getElementById('newProfileBtn'),
    profilesGrid: document.getElementById('profilesGrid'),
    loadingProfiles: document.getElementById('loadingProfiles'),
    emptyState: document.getElementById('emptyState'),
    
    // History tab
    historyList: document.getElementById('historyList'),
    loadingHistory: document.getElementById('loadingHistory'),
    
    // Settings
    themeSelect: document.getElementById('themeSelect'),
    autoRefresh: document.getElementById('autoRefresh'),
    
    // Modals
    profileModal: document.getElementById('profileModal'),
    modalTitle: document.getElementById('modalTitle'),
    modalClose: document.getElementById('modalClose'),
    profileForm: document.getElementById('profileForm'),
    cancelBtn: document.getElementById('cancelBtn'),
    saveBtn: document.getElementById('saveBtn'),
    
    confirmModal: document.getElementById('confirmModal'),
    confirmTitle: document.getElementById('confirmTitle'),
    confirmMessage: document.getElementById('confirmMessage'),
    confirmCancel: document.getElementById('confirmCancel'),
    confirmOk: document.getElementById('confirmOk'),
    
    // Form fields
    profileName: document.getElementById('profileName'),
    profileDescription: document.getElementById('profileDescription'),
    apiKey: document.getElementById('apiKey'),
    toggleApiKey: document.getElementById('toggleApiKey'),
    baseUrl: document.getElementById('baseUrl'),
    model: document.getElementById('model'),
    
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
    } else if (tabName === 'history') {
        loadHistory();
    }
}

// Profile Management
async function loadProfiles() {
    if (isLoading) return;
    
    isLoading = true;
    elements.loadingProfiles.style.display = 'block';
    elements.profilesGrid.style.display = 'none';
    elements.emptyState.style.display = 'none';
    
    try {
        const response = await API.getProfiles();
        profiles = response.data || [];
        
        await updateCurrentProfile();
        renderProfiles(profiles);
        
    } catch (error) {
        console.error('Failed to load profiles:', error);
        showToast('Failed to load profiles: ' + error.message, 'error');
    } finally {
        isLoading = false;
        elements.loadingProfiles.style.display = 'none';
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

function renderProfiles(profilesToRender) {
    const filteredProfiles = profilesToRender.filter(profile => {
        const searchTerm = elements.searchInput.value.toLowerCase();
        return profile.name.toLowerCase().includes(searchTerm) ||
               (profile.description && profile.description.toLowerCase().includes(searchTerm));
    });
    
    // Update dashboard stats whenever profiles are rendered
    updateDashboardStats(elements.currentProfileName.textContent !== 'None' ? elements.currentProfileName.textContent : null);
    
    if (filteredProfiles.length === 0) {
        elements.profilesGrid.style.display = 'none';
        elements.emptyState.style.display = 'block';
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
                    <button class="profile-menu-btn" onclick="showProfileMenu(event, '${sanitizeHtml(profile.name)}')">⋮</button>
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
    elements.loadingHistory.style.display = 'block';
    elements.historyList.innerHTML = '';
    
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
        
    } catch (error) {
        console.error('Failed to load history:', error);
        elements.historyList.innerHTML = '<div class="empty-state">Failed to load history</div>';
    } finally {
        elements.loadingHistory.style.display = 'none';
    }
}

// Event Listeners
document.addEventListener('DOMContentLoaded', async function() {
    // Initialize CSRF token
    csrfToken = await API.getCSRFToken();
    
    // Initialize theme
    initializeTheme();
    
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
    
    // Modal controls
    elements.modalClose.addEventListener('click', hideModal);
    elements.cancelBtn.addEventListener('click', hideModal);
    elements.saveBtn.addEventListener('click', saveProfile);
    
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
});

// Global functions for inline event handlers
window.activateProfile = activateProfile;
window.editProfile = editProfile;
window.deleteProfile = deleteProfile;
window.testProfile = testProfile;
window.showCreateModal = showCreateModal;

window.showProfileMenu = function(event, profileName) {
    // Simple context menu - could be enhanced later
    event.preventDefault();
    const menu = confirm(`Profile: ${profileName}\n\nChoose action:\n- OK: Delete Profile\n- Cancel: Test Profile`);
    
    if (menu) {
        deleteProfile(profileName);
    } else {
        testProfile(profileName);
    }
};