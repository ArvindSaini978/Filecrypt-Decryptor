// ==============================================================================
// Filecrypt Decryptor (Browser Extension) v1.1.0
// Copyright (C) 2026 ArvindSaini978 (https://github.com/ArvindSaini978)
// Repository: https://github.com/ArvindSaini978/Filecrypt-Decryptor
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
// ==============================================================================

(() => {
    'use strict';

    const DEFAULT_SETTINGS = {
        concurrency: 2,
        autoDecryptOnSelect: true,
        instantCnl: true,
        skipOffline: false,
        autoCopy: false,
        checkForUpdates: true,
        debugMode: false,
        blockAds: true
    };

    const CONCURRENCY_LABELS = {
        1: '1x (Safe)',
        2: '2x (Default)',
        3: '3x (Fast)',
        4: '4x (Max)'
    };

    const TARGET_ICONS = {
        file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/>',
        folder: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9L9.6 3.9A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
        shield: '<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="M12 8v4"/><path d="M12 16h.01"/>'
    };

    const UPDATE_CACHE_KEY = 'fc_ext_update_cache';

    function normalizeSettings(raw) {
        const merged = { ...DEFAULT_SETTINGS, ...(raw && typeof raw === 'object' ? raw : {}) };
        let conc = parseInt(merged.concurrency, 10);
        if (isNaN(conc) || conc < 1) conc = DEFAULT_SETTINGS.concurrency;
        if (conc > 4) conc = 4;
        return {
            concurrency: conc,
            autoDecryptOnSelect: Boolean(merged.autoDecryptOnSelect),
            instantCnl: Boolean(merged.instantCnl),
            skipOffline: Boolean(merged.skipOffline),
            autoCopy: Boolean(merged.autoCopy),
            checkForUpdates: Boolean(merged.checkForUpdates),
            debugMode: Boolean(merged.debugMode),
            blockAds: Boolean(merged.blockAds)
        };
    }

    function hasSettingsDiff(a, b) {
        if (!a || !b) return true;
        return (
            a.concurrency !== b.concurrency ||
            a.autoDecryptOnSelect !== b.autoDecryptOnSelect ||
            a.instantCnl !== b.instantCnl ||
            a.skipOffline !== b.skipOffline ||
            a.autoCopy !== b.autoCopy ||
            a.checkForUpdates !== b.checkForUpdates ||
            a.debugMode !== b.debugMode ||
            a.blockAds !== b.blockAds
        );
    }

    let settings = normalizeSettings(DEFAULT_SETTINGS);
    let currentSnap = {
        hasHostPermissions: true,
        globalEnabled: true,
        tabId: -1,
        isFilecrypt: false,
        isCloudflare: false,
        isContainer: false,
        containerKey: null,
        containerId: null,
        targetEnabled: true,
        effectiveEnabled: false
    };
    let activeTabUrl = '';
    let powerBusy = false;
    let localVersion = '1.1.0';
    let baseRepoUrl = 'https://github.com/ArvindSaini978/Filecrypt-Decryptor';
    let hostPermissionPatterns = [];

    // DOM Elements
    const headerLogo = document.getElementById('pop-header-logo');
    const appTitle = document.getElementById('pop-app-title');
    const statusDot = document.getElementById('pop-status-dot');
    const statusText = document.getElementById('pop-status-text');
    const verPill = document.getElementById('pop-ver-pill');
    const mainContent = document.getElementById('pop-main-content');

    const aboutName = document.getElementById('pop-about-name');
    const aboutVer = document.getElementById('pop-about-ver');
    const aboutDesc = document.getElementById('pop-about-desc');
    const aboutAuthor = document.getElementById('pop-about-author');
    const linkRepo = document.getElementById('pop-link-repo');
    const linkIssues = document.getElementById('pop-link-issues');
    const linkReleases = document.getElementById('pop-link-releases');
    const linkReleasesLabel = document.getElementById('pop-link-releases-label');

    const updateBanner = document.getElementById('pop-update-banner');
    const updateText = document.getElementById('pop-update-text');
    const aboutNavDot = document.getElementById('pop-about-nav-dot');

    const permBlock = document.getElementById('pop-perm-block');
    const grantPermBtn = document.getElementById('pop-grant-perm-btn');
    const toggleGlobal = document.getElementById('pop-toggle-global');
    const targetRow = document.getElementById('pop-target-row');
    const targetIcon = document.getElementById('pop-target-icon');
    const targetTitle = document.getElementById('pop-target-title');
    const containerBadge = document.getElementById('pop-container-badge');
    const targetSub = document.getElementById('pop-target-sub');
    const toggleTarget = document.getElementById('pop-toggle-target');

    const sumMode = document.getElementById('pop-sum-mode');
    const sumConc = document.getElementById('pop-sum-conc');
    const jumpSettingsBtn = document.getElementById('pop-jump-settings');

    const setConcurrency = document.getElementById('pop-set-concurrency');
    const setAutoSelect = document.getElementById('pop-set-autoselect');
    const setCnl = document.getElementById('pop-set-cnl');
    const setSkipOffline = document.getElementById('pop-set-skip-offline');
    const setAutoCopy = document.getElementById('pop-set-autocopy');
    const setUpdates = document.getElementById('pop-set-updates');
    const setDebug = document.getElementById('pop-set-debug');
    const setBlockAds = document.getElementById('pop-set-blockads');

    const restoreBtn = document.getElementById('pop-restore-btn');
    const restoreFill = document.getElementById('pop-restore-fill');
    const restoreLabel = document.getElementById('pop-restore-label');

    const navTabs = document.querySelectorAll('.nav-tab');
    const tabViews = {
        home: document.getElementById('view-home'),
        settings: document.getElementById('view-settings'),
        about: document.getElementById('view-about')
    };

    function setTargetIcon(type) {
        if (targetIcon && TARGET_ICONS[type]) {
            targetIcon.innerHTML = TARGET_ICONS[type];
        }
    }

    function setHeaderStatusState(state) {
        statusDot.className = state ? `status-dot ${state}` : 'status-dot';
        if (headerLogo) {
            headerLogo.className = state ? `logo ${state}` : 'logo';
        }
    }

    // Dynamically sync Name, Version, Description, Author, Host Permissions & Tag URLs from manifest.json
    try {
        const manifest = chrome.runtime.getManifest();
        if (manifest) {
            if (Array.isArray(manifest.host_permissions)) {
                hostPermissionPatterns = manifest.host_permissions;
            }
            if (manifest.name) {
                if (appTitle) appTitle.textContent = manifest.name;
                if (aboutName) aboutName.textContent = manifest.name;
            }
            if (manifest.version) {
                localVersion = String(manifest.version).trim();
                if (verPill) verPill.textContent = `v${localVersion}`;
                if (aboutVer) aboutVer.textContent = `Version ${localVersion} · GPL-3.0`;
            }
            if (manifest.description && aboutDesc) {
                aboutDesc.textContent = manifest.description;
            }
            if (manifest.author && aboutAuthor) {
                const cleanAuthor = String(manifest.author).trim();
                aboutAuthor.textContent = cleanAuthor;
                aboutAuthor.href = `https://github.com/${encodeURIComponent(cleanAuthor)}`;
            }
            if (manifest.homepage_url) {
                baseRepoUrl = manifest.homepage_url.replace(/\/+$/, '');
            }
            if (linkRepo) linkRepo.href = baseRepoUrl;
            if (linkIssues) linkIssues.href = `${baseRepoUrl}/issues`;
            if (linkReleases) {
                linkReleases.href = `${baseRepoUrl}/releases/tag/ext-v${localVersion}`;
            }
            if (linkReleasesLabel) {
                linkReleasesLabel.textContent = `🏷️ View Release & Changelog (v${localVersion})`;
            }
        }
    } catch { }

    function sendBgMessage(payload) {
        return new Promise((resolve) => {
            try {
                chrome.runtime.sendMessage(payload, (res) => {
                    if (chrome.runtime.lastError) {
                        resolve({ ok: false });
                    } else {
                        resolve(res || { ok: false });
                    }
                });
            } catch {
                resolve({ ok: false });
            }
        });
    }

    // =========================================================================
    // CENTRALIZED UPDATE CHECKER (DELEGATED TO BACKGROUND.JS)
    // =========================================================================
    function renderUpdateNotification(remoteVer, hasUpdateFlag) {
        const hasUpdate = Boolean(settings.checkForUpdates && hasUpdateFlag && remoteVer);
        if (hasUpdate) {
            const targetTagUrl = `${baseRepoUrl}/releases/tag/ext-v${remoteVer}`;
            if (updateBanner) {
                updateBanner.href = targetTagUrl;
                updateBanner.classList.add('visible');
            }
            if (updateText) {
                updateText.textContent = `★ Update v${remoteVer} Available — Download ↗`;
            }
            if (aboutNavDot) {
                aboutNavDot.classList.add('visible');
            }
            if (verPill) {
                verPill.classList.add('has-update');
                verPill.title = `Update v${remoteVer} available! Click to view in About tab.`;
            }
        } else {
            if (updateBanner) updateBanner.classList.remove('visible');
            if (aboutNavDot) aboutNavDot.classList.remove('visible');
            if (verPill) {
                verPill.classList.remove('has-update');
                verPill.title = '';
            }
        }
    }

    async function checkPopupUpdate(forceCheck = false) {
        if (!settings.checkForUpdates) {
            renderUpdateNotification(null, false);
            return;
        }
        const res = await sendBgMessage({
            type: 'CHECK_FOR_UPDATES',
            forceCheck: Boolean(forceCheck)
        });
        if (!settings.checkForUpdates) {
            renderUpdateNotification(null, false);
            return;
        }
        if (res && res.ok) {
            renderUpdateNotification(res.latestVersion, res.hasUpdate);
        }
    }

    // =========================================================================
    // BOTTOM TAB NAVIGATION
    // =========================================================================
    function switchTab(tabName) {
        cancelHoldRestore(false);
        navTabs.forEach((btn) => {
            btn.classList.toggle('active', btn.dataset.tab === tabName);
        });
        Object.entries(tabViews).forEach(([key, section]) => {
            if (section) section.classList.toggle('active', key === tabName);
        });
        if (mainContent) {
            mainContent.scrollTop = 0;
        }
    }

    navTabs.forEach((btn) => {
        btn.addEventListener('click', () => switchTab(btn.dataset.tab));
    });

    if (jumpSettingsBtn) {
        jumpSettingsBtn.addEventListener('click', () => switchTab('settings'));
    }

    if (verPill) {
        verPill.addEventListener('click', () => {
            if (verPill.classList.contains('has-update')) {
                switchTab('about');
            }
        });
    }

    // =========================================================================
    // POWER STATE UI & HOST PERMISSIONS
    // =========================================================================
    if (grantPermBtn) {
        grantPermBtn.addEventListener('click', async () => {
            try {
                if (chrome.permissions && chrome.permissions.request && hostPermissionPatterns.length > 0) {
                    const granted = await chrome.permissions.request({ origins: hostPermissionPatterns });
                    if (granted) {
                        await refreshPopupPowerState();
                    }
                }
            } catch { }
        });
    }

    function renderPowerState(snap) {
        if (!snap || typeof snap !== 'object') return;
        currentSnap = { ...currentSnap, ...snap };

        const missingPerms = currentSnap.hasHostPermissions === false;
        if (permBlock) {
            permBlock.classList.toggle('visible', missingPerms);
        }

        toggleGlobal.classList.toggle('on', Boolean(currentSnap.globalEnabled));

        if (!currentSnap.globalEnabled) {
            setHeaderStatusState('off');
            statusText.textContent = 'Disabled across all tabs';

            targetRow.classList.add('disabled-row');
            setTargetIcon('file');
            if (currentSnap.isContainer && currentSnap.containerId) {
                targetTitle.textContent = 'This Container';
                containerBadge.textContent = currentSnap.containerId;
                containerBadge.style.display = 'inline-block';
            } else {
                targetTitle.textContent = 'Current Tab';
                containerBadge.style.display = 'none';
            }
            targetSub.textContent = 'Disabled globally (enable Master Switch above)';
            toggleTarget.classList.remove('on');
            return;
        }

        if (missingPerms) {
            setHeaderStatusState('paused');
            statusText.textContent = 'Filecrypt site permission required';

            targetRow.classList.add('disabled-row');
            setTargetIcon('shield');
            targetTitle.textContent = 'Permission Needed';
            containerBadge.style.display = 'none';
            targetSub.textContent = 'Click "Grant Filecrypt Access" above to activate';
            toggleTarget.classList.remove('on');
            return;
        }

        if (!currentSnap.isFilecrypt) {
            setHeaderStatusState('');
            statusText.textContent = 'Global Active (Not a Filecrypt page)';

            targetRow.classList.add('disabled-row');
            setTargetIcon('file');
            targetTitle.textContent = 'Current Tab';
            containerBadge.style.display = 'none';
            targetSub.textContent = 'Open a Filecrypt container to toggle per-page';
            toggleTarget.classList.remove('on');
            return;
        }

        if (currentSnap.isCloudflare) {
            setHeaderStatusState('paused');
            statusText.textContent = 'Waiting for Cloudflare Check...';

            targetRow.classList.add('disabled-row');
            setTargetIcon('shield');
            targetTitle.textContent = 'Cloudflare Security Check';
            containerBadge.style.display = 'none';
            targetSub.textContent = 'Complete security check to load container';
            toggleTarget.classList.remove('on');
            return;
        }

        targetRow.classList.remove('disabled-row');
        const isTargetOn = Boolean(currentSnap.targetEnabled);
        toggleTarget.classList.toggle('on', isTargetOn);

        if (currentSnap.isContainer) {
            setTargetIcon('file');
            targetTitle.textContent = 'This Container';
            if (currentSnap.containerId) {
                containerBadge.textContent = currentSnap.containerId;
                containerBadge.style.display = 'inline-block';
            } else {
                containerBadge.style.display = 'none';
            }
            targetSub.textContent = isTargetOn
                ? 'Pause only on this container (survives Captcha)'
                : 'Paused on this container (click to resume live)';

            if (isTargetOn) {
                setHeaderStatusState('');
                statusText.textContent = currentSnap.containerId
                    ? `Active on Container ${currentSnap.containerId}`
                    : 'Active on this container';
            } else {
                setHeaderStatusState('paused');
                statusText.textContent = currentSnap.containerId
                    ? `Paused on Container ${currentSnap.containerId}`
                    : 'Paused on this container';
            }
        } else {
            setTargetIcon('folder');
            targetTitle.textContent = 'This Filecrypt Tab';
            containerBadge.style.display = 'none';
            targetSub.textContent = isTargetOn
                ? 'Pause extension on this tab only'
                : 'Paused on this tab (click to resume live)';

            if (isTargetOn) {
                setHeaderStatusState('');
                statusText.textContent = 'Active on this Filecrypt tab';
            } else {
                setHeaderStatusState('paused');
                statusText.textContent = 'Paused on this Filecrypt tab';
            }
        }
    }

    toggleGlobal.addEventListener('click', async () => {
        if (powerBusy) return;
        powerBusy = true;
        const nextEnabled = !currentSnap.globalEnabled;
        toggleGlobal.classList.toggle('on', nextEnabled);
        try {
            const snap = await sendBgMessage({
                type: 'SET_GLOBAL_POWER',
                enabled: nextEnabled,
                tabId: currentSnap.tabId
            });
            if (snap && snap.ok) {
                renderPowerState(snap);
            }
        } finally {
            powerBusy = false;
        }
    });

    toggleTarget.addEventListener('click', async () => {
        if (powerBusy || !currentSnap.globalEnabled || !currentSnap.isFilecrypt || currentSnap.isCloudflare) {
            return;
        }
        powerBusy = true;
        const nextTargetEnabled = !currentSnap.targetEnabled;
        toggleTarget.classList.toggle('on', nextTargetEnabled);
        try {
            const snap = await sendBgMessage({
                type: 'SET_TARGET_POWER',
                enabled: nextTargetEnabled,
                tabId: currentSnap.tabId,
                url: activeTabUrl
            });
            if (snap && snap.ok) {
                renderPowerState(snap);
            }
        } finally {
            powerBusy = false;
        }
    });

    // =========================================================================
    // SETTINGS SYNC & 1.8S HOLD-TO-RESTORE
    // =========================================================================
    const RESTORE_HOLD_MS = 1800;
    let isHoldingRestore = false;
    let restoreHoldStart = 0;
    let restoreHoldAnim = null;
    let restoreHoldTriggered = false;
    let restoreFeedbackLockUntil = 0;
    let shortClickPromptTimer = null;

    function setRestoreBarScale(ratio) {
        const clamped = Math.max(0, Math.min(1, ratio));
        restoreFill.style.transform = `scaleX(${clamped})`;
    }

    function syncSettingsUI() {
        setConcurrency.value = String(settings.concurrency || 2);
        setAutoSelect.classList.toggle('on', Boolean(settings.autoDecryptOnSelect));
        setCnl.classList.toggle('on', Boolean(settings.instantCnl));
        setSkipOffline.classList.toggle('on', Boolean(settings.skipOffline));
        setAutoCopy.classList.toggle('on', Boolean(settings.autoCopy));
        setUpdates.classList.toggle('on', Boolean(settings.checkForUpdates));
        setDebug.classList.toggle('on', Boolean(settings.debugMode));
        if (setBlockAds) {
            setBlockAds.classList.toggle('on', Boolean(settings.blockAds));
        }

        if (!settings.checkForUpdates) {
            renderUpdateNotification(null, false);
        }

        // Update Home Active Profile summary
        sumMode.textContent = settings.instantCnl ? 'CNL + Invisible' : 'Invisible Only';
        sumConc.textContent = CONCURRENCY_LABELS[settings.concurrency] || `${settings.concurrency}x`;

        if (!isHoldingRestore) {
            if (shortClickPromptTimer) {
                clearTimeout(shortClickPromptTimer);
                shortClickPromptTimer = null;
            }
            setRestoreBarScale(0);
            restoreBtn.classList.remove('is-holding');
            const isModified = hasSettingsDiff(settings, DEFAULT_SETTINGS);
            if (isModified) {
                restoreFeedbackLockUntil = 0;
                restoreBtn.disabled = false;
                restoreBtn.className = 'state-modified';
                restoreBtn.dataset.state = 'modified';
                restoreLabel.textContent = '↺ Restore Default Settings';
            } else if (Date.now() < restoreFeedbackLockUntil) {
                restoreBtn.disabled = true;
                restoreBtn.className = 'state-restored';
                restoreBtn.dataset.state = 'default';
                restoreLabel.textContent = '✓ Defaults Restored!';
            } else {
                restoreBtn.disabled = true;
                restoreBtn.className = 'state-default';
                restoreBtn.dataset.state = 'default';
                restoreLabel.textContent = '✓ Default Settings Active';
            }
        }
    }

    function saveSettings() {
        settings = normalizeSettings(settings);
        syncSettingsUI();
        try {
            chrome.storage.local.set({ fc_settings: settings }, () => {
                try { void chrome.runtime.lastError; } catch { }
            });
        } catch { }
    }

    setConcurrency.addEventListener('change', () => {
        settings.concurrency = Math.min(4, Math.max(1, parseInt(setConcurrency.value, 10) || 2));
        saveSettings();
    });

    setAutoSelect.addEventListener('click', () => {
        settings.autoDecryptOnSelect = !settings.autoDecryptOnSelect;
        saveSettings();
    });

    setCnl.addEventListener('click', () => {
        settings.instantCnl = !settings.instantCnl;
        saveSettings();
    });

    setSkipOffline.addEventListener('click', () => {
        settings.skipOffline = !settings.skipOffline;
        saveSettings();
    });

    setAutoCopy.addEventListener('click', () => {
        settings.autoCopy = !settings.autoCopy;
        saveSettings();
    });

    setUpdates.addEventListener('click', () => {
        settings.checkForUpdates = !settings.checkForUpdates;
        saveSettings();
        if (settings.checkForUpdates) {
            checkPopupUpdate(true);
        }
    });

    setDebug.addEventListener('click', () => {
        settings.debugMode = !settings.debugMode;
        saveSettings();
    });

    if (setBlockAds) {
        setBlockAds.addEventListener('click', () => {
            settings.blockAds = !settings.blockAds;
            saveSettings();
        });
    }

    function cancelHoldRestore(wasShortClick = false) {
        if (restoreHoldAnim) {
            cancelAnimationFrame(restoreHoldAnim);
            restoreHoldAnim = null;
        }
        if (isHoldingRestore) {
            isHoldingRestore = false;
            restoreBtn.classList.remove('is-holding');
            setRestoreBarScale(0);
            syncSettingsUI();
            if (wasShortClick && !restoreHoldTriggered && restoreBtn.dataset.state === 'modified') {
                restoreLabel.textContent = 'Hold for 2s to Restore Defaults';
                shortClickPromptTimer = setTimeout(() => {
                    shortClickPromptTimer = null;
                    if (!isHoldingRestore && restoreBtn.dataset.state === 'modified') {
                        restoreLabel.textContent = '↺ Restore Default Settings';
                    }
                }, 1600);
            }
        }
    }

    function tickRestoreHold() {
        if (!isHoldingRestore) return;
        const elapsed = performance.now() - restoreHoldStart;
        const ratio = Math.min(1, elapsed / RESTORE_HOLD_MS);
        setRestoreBarScale(ratio);

        if (ratio >= 1) {
            restoreHoldTriggered = true;
            isHoldingRestore = false;
            restoreBtn.classList.remove('is-holding');
            setRestoreBarScale(0);

            settings = normalizeSettings(DEFAULT_SETTINGS);
            restoreFeedbackLockUntil = Date.now() + 1600;
            saveSettings();
            if (settings.checkForUpdates) {
                checkPopupUpdate(false);
            }

            setTimeout(() => {
                restoreFeedbackLockUntil = 0;
                syncSettingsUI();
            }, 1600);
            return;
        }
        restoreHoldAnim = requestAnimationFrame(tickRestoreHold);
    }

    restoreBtn.addEventListener('pointerdown', (e) => {
        if (e.button !== 0) return;
        if (restoreBtn.dataset.state === 'modified') {
            if (shortClickPromptTimer) {
                clearTimeout(shortClickPromptTimer);
                shortClickPromptTimer = null;
            }
            isHoldingRestore = true;
            restoreHoldTriggered = false;
            restoreHoldStart = performance.now();
            restoreBtn.classList.add('is-holding');
            restoreLabel.textContent = 'Hold to Restore Defaults...';
            setRestoreBarScale(0.02);
            restoreHoldAnim = requestAnimationFrame(tickRestoreHold);
        }
    });

    restoreBtn.addEventListener('pointerup', () => {
        if (isHoldingRestore) {
            const elapsed = performance.now() - restoreHoldStart;
            cancelHoldRestore(elapsed < RESTORE_HOLD_MS);
        }
    });

    restoreBtn.addEventListener('pointerleave', () => {
        if (isHoldingRestore) {
            cancelHoldRestore(false);
        }
    });

    restoreBtn.addEventListener('pointercancel', () => {
        if (isHoldingRestore) {
            cancelHoldRestore(false);
        }
    });

    window.addEventListener('blur', () => {
        if (isHoldingRestore) {
            cancelHoldRestore(false);
        }
    });

    async function refreshPopupPowerState() {
        if (powerBusy) return;
        const snap = await sendBgMessage({
            type: 'GET_POPUP_STATE',
            tabId: currentSnap.tabId
        });
        if (snap && snap.ok) {
            renderPowerState(snap);
        }
    }

    // Live two-way sync if settings, update cache, or power state change externally
    chrome.storage.onChanged.addListener(async (changes, areaName) => {
        if (!changes) return;
        if (areaName === 'local') {
            if ('fc_settings' in changes) {
                settings = normalizeSettings(changes.fc_settings.newValue);
                syncSettingsUI();
                if (settings.checkForUpdates) {
                    checkPopupUpdate(false);
                }
            } else if (UPDATE_CACHE_KEY in changes && settings.checkForUpdates) {
                checkPopupUpdate(false);
            }
            if ('fc_power_state' in changes) {
                await refreshPopupPowerState();
            }
        } else if (areaName === 'session' && 'fc_disabled_tabs' in changes) {
            await refreshPopupPowerState();
        }
    });

    if (chrome.permissions && chrome.permissions.onAdded) {
        chrome.permissions.onAdded.addListener(() => refreshPopupPowerState());
    }
    if (chrome.permissions && chrome.permissions.onRemoved) {
        chrome.permissions.onRemoved.addListener(() => refreshPopupPowerState());
    }

    // Live sync if the underlying active tab finishes loading or navigates while popup is open
    if (chrome.tabs && chrome.tabs.onUpdated) {
        chrome.tabs.onUpdated.addListener(async (tabId, changeInfo, tab) => {
            if (tabId !== currentSnap.tabId) return;
            if (tab && typeof tab.url === 'string') {
                activeTabUrl = tab.url;
            }
            if (changeInfo.url || changeInfo.status === 'complete') {
                await refreshPopupPowerState();
            }
        });
    }

    // =========================================================================
    // INITIALIZE POPUP
    // =========================================================================
    async function initPopup() {
        try {
            const res = await chrome.storage.local.get(['fc_settings']);
            settings = normalizeSettings(res && res.fc_settings);
        } catch {
            settings = normalizeSettings(DEFAULT_SETTINGS);
        }
        syncSettingsUI();
        checkPopupUpdate(false);

        let tabId = -1;
        try {
            const [activeTab] = await chrome.tabs.query({ active: true, currentWindow: true });
            if (activeTab && Number.isInteger(activeTab.id)) {
                tabId = activeTab.id;
                activeTabUrl = activeTab.url || '';
            }
        } catch { }

        const snap = await sendBgMessage({
            type: 'GET_POPUP_STATE',
            tabId
        });
        if (snap && snap.ok) {
            renderPowerState(snap);
        }
    }

    initPopup();
})();