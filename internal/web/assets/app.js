// Application State
let currentEditingProfile = null;
let currentEditingTemplate = null;
let profiles = [];
let templates = [];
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
    
    // Templates dashboard stats
    totalTemplates: document.getElementById('totalTemplates'),
    builtinTemplatesStat: document.getElementById('builtinTemplatesStat'),
    customTemplatesStat: document.getElementById('customTemplatesStat'),
    templatesStatus: document.getElementById('templatesStatus'),
    
    // Profiles tab
    searchInput: document.getElementById('searchInput'),
    newProfileBtn: document.getElementById('newProfileBtn'),
    profilesGrid: document.getElementById('profilesGrid'),
    loadingProfiles: document.getElementById('loadingProfiles'),
    emptyState: document.getElementById('emptyState'),
    
    // Templates tab
    searchTemplatesInput: document.getElementById('searchTemplatesInput'),
    newTemplateBtn: document.getElementById('newTemplateBtn'),
    templatesGrid: document.getElementById('templatesGrid'),
    loadingTemplates: document.getElementById('loadingTemplates'),
    emptyTemplatesState: document.getElementById('emptyTemplatesState'),
    
    // History tab
    historyList: document.getElementById('historyList'),
    loadingHistory: document.getElementById('loadingHistory'),
    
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
    elements.loadingTemplates.style.display = 'block';
    elements.templatesGrid.style.display = 'none';
    elements.emptyTemplatesState.style.display = 'none';

    try {
        const response = await API.getTemplates();
        templates = response.data;
        renderTemplates(templates);
        updateTemplateStats();
    } catch (error) {
        console.error('Failed to load templates:', error);
        showToast('Failed to load templates', 'error');
    } finally {
        isLoading = false;
        elements.loadingTemplates.style.display = 'none';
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
    if (templatesToRender.length === 0) {
        elements.templatesGrid.style.display = 'none';
        elements.emptyTemplatesState.style.display = 'block';
        return;
    }

    elements.templatesGrid.style.display = 'grid';
    elements.emptyTemplatesState.style.display = 'none';

    const html = templatesToRender.map(template => `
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
                console.log('Profile menu clicked for:', profileName);
                showProfileMenu(e, profileName);
            } else if (templateName) {
                console.log('Template menu clicked for:', templateName);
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
    console.log('showProfileMenu called with:', event, profileName);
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
    console.log('showTemplateMenu called with:', event, templateName);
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