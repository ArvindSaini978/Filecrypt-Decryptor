// ==============================================================================
// Filecrypt Decryptor (Browser Extension) v1.2.0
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

(function () {
    'use strict';

    const lowerPath = window.location.pathname.toLowerCase();
    if (
        lowerPath.startsWith('/cdn-cgi/') ||
        lowerPath.startsWith('/helper.html') ||
        lowerPath.startsWith('/dlc/')
    ) {
        return;
    }

    function getCleanFilecryptUrl() {
        try {
            const u = new URL(window.location.href);
            const keysToDelete = [];
            u.searchParams.forEach((_, k) => {
                if (/^__cf_chl_/i.test(k)) {
                    keysToDelete.push(k);
                }
            });
            keysToDelete.forEach((k) => u.searchParams.delete(k));
            return u.toString();
        } catch (e) {
            return window.location.href.split('?')[0];
        }
    }

    function isCloudflareChallengeScreen() {
        if (document.querySelector('#page, form#cform, .protection, .window.container table, table td.status')) {
            return false;
        }
        return document.title === 'Just a moment...';
    }

    const hasCfChlParam = window.location.search.includes('__cf_chl_');
    const isCfScreen = isCloudflareChallengeScreen();

    if (hasCfChlParam || isCfScreen) {
        // Case 1: Real Filecrypt page is loaded, but ?__cf_chl_... is still in the address bar.
        // Silently clean the URL in-place so future refreshes never re-send a stale token.
        if (hasCfChlParam && !isCfScreen) {
            try {
                window.history.replaceState(null, '', getCleanFilecryptUrl());
            } catch (e) { }
        } else {
            // Case 2: On Cloudflare "Just a moment..." screen.
            // Only show the helper banner if the page is genuinely stuck on ?__cf_chl_...
            if (hasCfChlParam) {
                (function monitorStuckCloudflareChallenge() {
                    const cfInstanceId = `fc_cf_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`;
                    document.dispatchEvent(new CustomEvent('fc-force-teardown', { detail: cfInstanceId }));

                    const cfAbort = new AbortController();
                    let bannerDismissed = false;
                    let cspViolationDetected = false;
                    let checkTimer = null;

                    const removeCfBanner = () => {
                        const existing = document.getElementById('fc-cf-blocked-banner');
                        if (existing) existing.remove();
                    };

                    const onCfRuntimeMessage = (msg, _sender, sendResponse) => {
                        if (!msg) return false;
                        if (msg.type === 'FC_PING') {
                            sendResponse({ ok: true, active: !bannerDismissed, instanceId: cfInstanceId });
                            return false;
                        }
                        if (msg.type === 'FC_DEACTIVATE') {
                            stopMonitoring();
                            sendResponse({ ok: true });
                            return false;
                        }
                        return false;
                    };

                    const stopMonitoring = () => {
                        if (bannerDismissed) return;
                        bannerDismissed = true;
                        if (checkTimer !== null) {
                            clearInterval(checkTimer);
                            checkTimer = null;
                        }
                        cfAbort.abort();
                        try {
                            if (typeof chrome !== 'undefined' && chrome.runtime && chrome.runtime.onMessage) {
                                chrome.runtime.onMessage.removeListener(onCfRuntimeMessage);
                            }
                        } catch (e) { }
                        removeCfBanner();
                        if (document.documentElement) {
                            delete document.documentElement.dataset.fcMounted;
                        }
                    };

                    document.addEventListener('securitypolicyviolation', (e) => {
                        const blocked = (e && (e.blockedURI || e.violatedDirective)) || '';
                        if (blocked.includes('cdn-cgi') || blocked.includes('cloudflare') || blocked.includes('script-src')) {
                            cspViolationDetected = true;
                        }
                    }, { once: true, signal: cfAbort.signal });

                    try {
                        if (typeof chrome !== 'undefined' && chrome.runtime && chrome.runtime.onMessage) {
                            chrome.runtime.onMessage.addListener(onCfRuntimeMessage);
                        }
                    } catch (e) { }

                    document.addEventListener('fc-force-teardown', (e) => {
                        if (e && typeof e.detail === 'string' && e.detail !== cfInstanceId) {
                            stopMonitoring();
                        }
                    }, { signal: cfAbort.signal });

                    document.addEventListener('fc-watchdog-ping', () => {
                        try {
                            if (typeof chrome !== 'undefined' && chrome.runtime && chrome.runtime.id && document.documentElement) {
                                document.documentElement.dataset.fcPong = '1';
                            } else {
                                stopMonitoring();
                            }
                        } catch (e) {
                            stopMonitoring();
                        }
                    }, { signal: cfAbort.signal });

                    const renderCfBlockedBanner = () => {
                        if (bannerDismissed || !document.body || document.getElementById('fc-cf-blocked-banner')) return;

                        try {
                            if (!(typeof chrome !== 'undefined' && chrome.runtime && chrome.runtime.id)) return;
                            chrome.runtime.sendMessage(
                                { type: 'CHECK_TAB_POWER', url: window.location.href },
                                (res) => {
                                    try {
                                        if (chrome.runtime && chrome.runtime.lastError) return;
                                        if (res && res.enabled === false) return;
                                        if (bannerDismissed || document.getElementById('fc-cf-blocked-banner')) return;

                                        if (document.documentElement) {
                                            document.documentElement.dataset.fcMounted = 'true';
                                        }

                                        const cleanUrl = getCleanFilecryptUrl();
                                        const banner = document.createElement('aside');
                                        banner.id = 'fc-cf-blocked-banner';
                                        banner.style.cssText = [
                                            'display:block !important',
                                            'visibility:visible !important',
                                            'opacity:1 !important',
                                            'position:fixed !important',
                                            'top:24px !important',
                                            'left:50% !important',
                                            'transform:translateX(-50%) !important',
                                            'z-index:2147483647 !important',
                                            'width:500px !important',
                                            'max-width:calc(100vw - 32px) !important',
                                            'padding:16px 18px !important',
                                            'background:rgb(23, 32, 54) !important',
                                            'border:1px solid rgba(56, 189, 248, 0.55) !important',
                                            'border-left:4px solid #38bdf8 !important',
                                            'border-radius:10px !important',
                                            'box-shadow:0 6px 20px rgba(15, 23, 42, 0.22) !important',
                                            'font-family:system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif !important',
                                            'color:#f1f5f9 !important',
                                            'box-sizing:border-box !important',
                                            'text-align:left !important'
                                        ].join(';');

                                        banner.innerHTML = `
                                            <div style="display:flex !important;visibility:visible !important;align-items:center !important;justify-content:space-between !important;gap:12px !important;margin-bottom:10px !important;">
                                                <div style="display:block !important;font-size:16px !important;font-weight:700 !important;color:#ffdb17 !important;line-height:1.3 !important;">
                                                    🛡️ Stuck on Cloudflare Security Check?
                                                </div>
                                                <button id="fc-cf-banner-close" type="button" title="Dismiss" style="display:inline-flex !important;align-items:center !important;justify-content:center !important;font-family:inherit !important;background:rgba(255,255,255,0.07) !important;border:1px solid rgba(255,255,255,0.14) !important;border-radius:6px !important;color:#94a3b8 !important;width:24px !important;height:24px !important;cursor:pointer !important;font-size:12px !important;font-weight:700 !important;line-height:1 !important;flex-shrink:0 !important;">✕</button>
                                            </div>
                                            <div style="display:block !important;visibility:visible !important;font-size:13px !important;line-height:1.5 !important;color:#e4e9ef !important;margin-bottom:12px !important;">
                                                <div style="display:block !important;margin-bottom:6px !important;">
                                                    <strong style="color:#f8fafc !important;">1.</strong> Try clicking the clean container URL below to reload without the stuck token.
                                                </div>
                                                <div style="display:block !important;">
                                                    <strong style="color:#f8fafc !important;">2.</strong> If it stays stuck, another ad-blocker's CSP/filter rule is blocking Cloudflare. Disable your other ad-blocker on <code id="fc-cf-host-code" style="font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace !important;background:rgba(255,255,255,0.08) !important;padding:1px 5px !important;border-radius:4px !important;color:#5bcdff !important;"></code> <span style="color:#b4c4d9 !important;">(you can disable it temporarily and turn it back on right after Filecrypt loads — Filecrypt Decryptor also has a built-in Ad &amp; Popup Shield)</span>, then click the clean URL below:
                                                </div>
                                            </div>
                                            <a id="fc-cf-clean-link" href="#" style="display:block !important;visibility:visible !important;padding:8px 11px !important;background:rgba(56,189,248,0.11) !important;border:1px solid rgba(56,189,248,0.38) !important;border-radius:7px !important;color:#50c9ff !important;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace !important;font-size:12px !important;font-weight:600 !important;text-decoration:none !important;word-break:break-all !important;transition:background-color 0.15s ease,border-color 0.15s ease !important;"></a>
                                        `;

                                        const hostCodeEl = banner.querySelector('#fc-cf-host-code');
                                        if (hostCodeEl) hostCodeEl.textContent = window.location.hostname;
                                        const cleanLinkEl = banner.querySelector('#fc-cf-clean-link');
                                        if (cleanLinkEl) {
                                            cleanLinkEl.href = cleanUrl;
                                            cleanLinkEl.textContent = `🔗 ${cleanUrl}`;
                                        }

                                        (document.documentElement || document.body).appendChild(banner);

                                        const closeBtn = document.getElementById('fc-cf-banner-close');
                                        if (closeBtn) {
                                            closeBtn.addEventListener('click', () => {
                                                stopMonitoring();
                                            });
                                        }

                                        const cleanLink = document.getElementById('fc-cf-clean-link');
                                        if (cleanLink) {
                                            cleanLink.addEventListener('mouseenter', () => {
                                                cleanLink.style.background = 'rgba(56,189,248,0.2)';
                                                cleanLink.style.borderColor = '#38bdf8';
                                            });
                                            cleanLink.addEventListener('mouseleave', () => {
                                                cleanLink.style.background = 'rgba(56,189,248,0.11)';
                                                cleanLink.style.borderColor = 'rgba(56,189,248,0.38)';
                                            });
                                            cleanLink.addEventListener('click', (e) => {
                                                e.preventDefault();
                                                window.location.replace(cleanUrl);
                                            });
                                        }
                                    } catch (e) { }
                                }
                            );
                        } catch (e) { }
                    };

                    let readyTs = document.readyState === 'complete' ? performance.now() : null;
                    checkTimer = setInterval(() => {
                        if (bannerDismissed || !isCloudflareChallengeScreen() || !window.location.search.includes('__cf_chl_')) {
                            stopMonitoring();
                            return;
                        }

                        const visibleWidget = document.querySelector(
                            'iframe[src*="challenges.cloudflare.com"], iframe[id^="cf-chl-widget"], .cf-turnstile iframe'
                        );
                        if (visibleWidget) {
                            const rect = visibleWidget.getBoundingClientRect();
                            if (rect.width > 10 && rect.height > 10) {
                                removeCfBanner();
                                return;
                            }
                        }

                        if (readyTs === null) {
                            if (document.readyState === 'complete') {
                                readyTs = performance.now();
                            }
                            return;
                        }

                        const stuckElapsed = performance.now() - readyTs;
                        const thresholdMs = cspViolationDetected ? 2400 : 3000;
                        if (stuckElapsed >= thresholdMs) {
                            renderCfBlockedBanner();
                        }
                    }, 250);
                })();
            }
            return;
        }
    }

    const INSTANCE_ID = `fc_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`;
    const IS_FIREFOX = typeof navigator !== 'undefined' && /Firefox\//i.test(navigator.userAgent || '');

    // 1) Synchronously tear down any live previous instance (Chromium)
    document.dispatchEvent(new CustomEvent('fc-force-teardown', { detail: INSTANCE_ID }));
    // 2) Delegate any orphaned DOM cleanup (e.g., after Firefox kills old sandbox on reload) to page-shield.js
    document.dispatchEvent(new CustomEvent('fc-cleanup-dom'));

    let isTornDown = false;
    const abortController = new AbortController();
    const teardownCallbacks = [];
    let initTimerId = null;
    let heartbeatTimerId = null;
    let lifecyclePort = null;
    let styleEl = null;

    function setShieldActive(active) {
        try {
            if (document.documentElement) {
                if (active) {
                    document.documentElement.dataset.fcShieldActive = 'true';
                } else {
                    delete document.documentElement.dataset.fcShieldActive;
                }
            }
            document.dispatchEvent(new CustomEvent('fc-shield-toggle', { detail: Boolean(active) }));
        } catch (e) { }
    }

    const DEFAULT_SETTINGS = {
        concurrency: 2,            // Default 2x (Max 4x) to avoid rate limits
        autoDecryptOnSelect: true, // Auto-decrypt when user selects a host from dropdown
        instantCnl: true,
        skipOffline: false,
        autoCopy: false,
        checkForUpdates: true,
        debugMode: false,
        blockAds: true
    };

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
    let onSettingsExternalSync = null;
    const debugEntries = [];
    let debugCopyBtn = null;
    let toastAnimFrame = null;

    function isExtensionContextValid() {
        try {
            return Boolean(typeof chrome !== 'undefined' && chrome.runtime && chrome.runtime.id);
        } catch (e) {
            return false;
        }
    }

    function sendBgMessage(payload) {
        return new Promise((resolve) => {
            if (isTornDown || !isExtensionContextValid()) {
                resolve({ ok: false, error: 'Extension context invalidated' });
                return;
            }
            try {
                chrome.runtime.sendMessage(payload, (res) => {
                    try {
                        if (isTornDown || !isExtensionContextValid()) {
                            resolve({ ok: false, error: 'Extension context invalidated' });
                            return;
                        }
                        if (chrome.runtime.lastError) {
                            resolve({ ok: false, error: chrome.runtime.lastError.message });
                        } else {
                            resolve(res || { ok: false });
                        }
                    } catch (cbErr) {
                        resolve({ ok: false, error: cbErr.message });
                    }
                });
            } catch (err) {
                resolve({ ok: false, error: err.message });
            }
        });
    }

    function loadSettings() {
        return new Promise((resolve) => {
            if (isTornDown || !isExtensionContextValid()) {
                resolve(settings);
                return;
            }
            try {
                if (chrome.storage && chrome.storage.local) {
                    chrome.storage.local.get(['fc_settings'], (res) => {
                        try {
                            if (chrome.runtime && chrome.runtime.lastError) {
                                resolve(settings);
                                return;
                            }
                            settings = normalizeSettings(res && res.fc_settings);
                        } catch (err) {
                            settings = normalizeSettings(DEFAULT_SETTINGS);
                        }
                        resolve(settings);
                    });
                } else {
                    resolve(settings);
                }
            } catch (e) {
                resolve(settings);
            }
        });
    }

    function saveSettings(feedbackMsg) {
        if (isTornDown) return;
        settings = normalizeSettings(settings);
        if (isExtensionContextValid()) {
            try {
                if (chrome.storage && chrome.storage.local) {
                    chrome.storage.local.set({ fc_settings: settings }, () => {
                        try { void (chrome.runtime && chrome.runtime.lastError); } catch (e) { }
                    });
                }
            } catch (e) { }
        }
        if (feedbackMsg) {
            showToast('Setting Updated', feedbackMsg, 'success', 5000);
        }
    }

    const onStorageChanged = (changes, areaName) => {
        if (isTornDown || !isExtensionContextValid() || areaName !== 'local' || !changes || !('fc_settings' in changes)) {
            return;
        }
        const prevSettings = { ...settings };
        const nextSettings = normalizeSettings(changes.fc_settings.newValue);
        if (!hasSettingsDiff(prevSettings, nextSettings)) {
            return;
        }
        settings = nextSettings;
        if (typeof onSettingsExternalSync === 'function') {
            onSettingsExternalSync(prevSettings, nextSettings);
        }
    };

    const onRuntimeMessage = (msg, sender, sendResponse) => {
        if (!msg || isTornDown) return false;
        if (msg.type === 'FC_PING') {
            sendResponse({ ok: true, active: !isTornDown, instanceId: INSTANCE_ID });
            return false;
        }
        if (msg.type === 'FC_DEACTIVATE') {
            teardownDecryptor();
            sendResponse({ ok: true });
            return false;
        }
        return false;
    };

    function teardownDecryptor() {
        if (isTornDown) return;
        isTornDown = true;

        // If deactivated while context is still valid (e.g., popup toggle), cancel in-flight BG jobs & DNR rules
        if (isExtensionContextValid()) {
            try {
                chrome.runtime.sendMessage({ type: 'CANCEL_TAB_JOBS' }, () => {
                    try { void (chrome.runtime && chrome.runtime.lastError); } catch (e) { }
                });
            } catch (e) { }
        }

        if (initTimerId !== null) {
            clearTimeout(initTimerId);
            initTimerId = null;
        }
        if (heartbeatTimerId !== null) {
            clearInterval(heartbeatTimerId);
            heartbeatTimerId = null;
        }
        if (toastAnimFrame) {
            cancelAnimationFrame(toastAnimFrame);
            toastAnimFrame = null;
        }

        abortController.abort();

        try {
            if (lifecyclePort) {
                lifecyclePort.disconnect();
                lifecyclePort = null;
            }
        } catch (e) { }

        try {
            if (typeof chrome !== 'undefined' && chrome.storage && chrome.storage.onChanged) {
                chrome.storage.onChanged.removeListener(onStorageChanged);
            }
        } catch (e) { }

        try {
            if (typeof chrome !== 'undefined' && chrome.runtime && chrome.runtime.onMessage) {
                chrome.runtime.onMessage.removeListener(onRuntimeMessage);
            }
        } catch (e) { }

        while (teardownCallbacks.length > 0) {
            const fn = teardownCallbacks.pop();
            try { fn(); } catch (e) { }
        }

        if (styleEl && styleEl.parentNode) {
            styleEl.remove();
        }

        // Delegate full DOM restoration & shield disable to page-shield.js (single source of truth)
        setShieldActive(false);
        try {
            document.dispatchEvent(new CustomEvent('fc-cleanup-dom'));
        } catch (e) { }
    }

    function checkContextAlive() {
        if (!isTornDown && !isExtensionContextValid()) {
            teardownDecryptor();
        }
    }

    // Synchronous pong responder for page-shield.js MAIN-world watchdog (detects Firefox uninstall/disable)
    document.addEventListener('fc-watchdog-ping', () => {
        if (!isTornDown && isExtensionContextValid()) {
            if (document.documentElement) {
                document.documentElement.dataset.fcPong = '1';
            }
        } else if (!isTornDown) {
            teardownDecryptor();
        }
    }, { signal: abortController.signal });

    document.addEventListener('fc-force-teardown', (e) => {
        if (isTornDown || !e) return;
        let incomingId = null;
        try {
            if (typeof e.detail === 'string') {
                incomingId = e.detail;
            } else if (e.detail && typeof e.detail.newInstanceId === 'string') {
                incomingId = e.detail.newInstanceId;
            }
        } catch (err) { }
        if (incomingId && incomingId !== INSTANCE_ID) {
            teardownDecryptor();
        }
    }, { signal: abortController.signal });

    document.addEventListener('fc-cnl-popup-blocked', () => {
        if (isTornDown) return;
        showToast(
            "Click'n Load Popup Blocked by Browser",
            'Allow pop-ups for this site in your address bar to use JDownloader CNL, or use "Copy Links" in the toolbar.',
            'warn',
            6000
        );
    }, { signal: abortController.signal });

    window.addEventListener('focus', checkContextAlive, { signal: abortController.signal });
    window.addEventListener('pageshow', (e) => {
        checkContextAlive();
        if (isTornDown || !isExtensionContextValid()) return;
        if (e && e.persisted) {
            checkTabPowerAllowed().then((allowed) => {
                if (!isTornDown && !allowed) {
                    teardownDecryptor();
                }
            });
        }
    }, { signal: abortController.signal });
    document.addEventListener('visibilitychange', () => {
        if (!document.hidden) checkContextAlive();
    }, { signal: abortController.signal });

    // Only run content.js interval on Chromium (Firefox uses the MAIN-world watchdog in page-shield.js)
    if (!IS_FIREFOX) {
        heartbeatTimerId = setInterval(checkContextAlive, 350);
    }

    if (isExtensionContextValid()) {
        try {
            if (chrome.storage && chrome.storage.onChanged) {
                chrome.storage.onChanged.addListener(onStorageChanged);
            }
        } catch (e) { }
        try {
            if (chrome.runtime && chrome.runtime.onMessage) {
                chrome.runtime.onMessage.addListener(onRuntimeMessage);
            }
        } catch (e) { }
        try {
            if (chrome.runtime && chrome.runtime.connect) {
                lifecyclePort = chrome.runtime.connect({ name: 'fc-lifecycle' });
                lifecyclePort.onDisconnect.addListener(() => {
                    lifecyclePort = null;
                    // Only tear down if context is actually invalidated (never on 30s MV3 SW idle)
                    checkContextAlive();
                });
            }
        } catch (e) { }
    }

    // Unified 5-Second Notification Card (1px border + 4px left border + bottom progress bar + [✕])
    function showToast(title, subtitle = '', type = 'info', durationMs = 5000) {
        if (isTornDown || !document.body) return;

        if (
            (subtitle === 'success' || subtitle === 'info' || subtitle === 'warn') &&
            arguments.length === 2
        ) {
            type = subtitle;
            subtitle = title;
            title = type === 'success' ? 'Decryptor Notification' : 'Hold to Force Re-Decrypt';
        }

        let toast = document.getElementById('fc-float-toast');
        if (!toast) {
            toast = document.createElement('div');
            toast.id = 'fc-float-toast';
            document.body.appendChild(toast);
        }

        if (toastAnimFrame) {
            cancelAnimationFrame(toastAnimFrame);
            toastAnimFrame = null;
        }

        const iconMap = {
            success: '✓',
            info: '💡',
            warn: '⚠️'
        };
        const iconChar = iconMap[type] || '💡';

        toast.className = `fc-toast-card toast-${type} visible`;
        toast.innerHTML = `
            <div class="fc-toast-icon">${iconChar}</div>
            <div class="fc-toast-body">
                <div class="fc-toast-title">${title}</div>
                ${subtitle ? `<div class="fc-toast-sub">${subtitle}</div>` : ''}
            </div>
            <button type="button" class="fc-toast-close" title="Dismiss">✕</button>
            <div class="fc-toast-progress-track">
                <div class="fc-toast-progress-bar" id="fc-toast-bar"></div>
            </div>
        `;

        const barEl = toast.querySelector('#fc-toast-bar');
        const closeBtn = toast.querySelector('.fc-toast-close');

        let isPaused = false;
        let elapsedBeforePause = 0;
        let lastStart = performance.now();

        const dismissToast = () => {
            if (toastAnimFrame) {
                cancelAnimationFrame(toastAnimFrame);
                toastAnimFrame = null;
            }
            toast.classList.remove('visible');
        };

        closeBtn.addEventListener('click', dismissToast);

        toast.onmouseenter = () => {
            if (!isPaused) {
                isPaused = true;
                elapsedBeforePause += performance.now() - lastStart;
            }
        };
        toast.onmouseleave = () => {
            if (isPaused) {
                isPaused = false;
                lastStart = performance.now();
            }
        };

        const tick = (now) => {
            if (isTornDown) {
                toastAnimFrame = null;
                return;
            }
            const totalElapsed = isPaused
                ? elapsedBeforePause
                : elapsedBeforePause + (now - lastStart);
            const remainingPct = Math.max(0, 100 - (totalElapsed / durationMs) * 100);
            if (barEl) {
                barEl.style.setProperty('width', `${remainingPct}%`, 'important');
            }
            if (totalElapsed >= durationMs) {
                dismissToast();
                return;
            }
            toastAnimFrame = requestAnimationFrame(tick);
        };

        toastAnimFrame = requestAnimationFrame(tick);
    }

    // Privacy-safe logger (Never logs cookies, IPs, or personal data)
    function dlog(tag, message, data = null) {
        const now = new Date();
        const ts = now.toTimeString().split(' ')[0] + '.' + String(now.getMilliseconds()).padStart(3, '0');
        let entry = `[${ts}] [${tag}] ${message}`;
        if (data !== null && data !== undefined) {
            try {
                entry += '\n' + (typeof data === 'string' ? data : JSON.stringify(data, null, 2));
            } catch (e) {
                entry += '\n' + String(data);
            }
        }
        debugEntries.push(entry);
        if (debugCopyBtn && settings.debugMode) {
            debugCopyBtn.textContent = `📋 Copy Log (${debugEntries.length})`;
        }
        if (settings.debugMode) {
            console.log(
                `%c[Filecrypt-Decryptor ${tag}]%c ${message}`,
                'color:#38bdf8;font-weight:bold',
                'color:inherit',
                data !== null ? data : ''
            );
        }
    }

    // ------------------------------------------------------------------------
    // 1. INJECTED STYLES (mounted safely in mountWhenReady())
    // ------------------------------------------------------------------------
    const style = document.createElement('style');
    style.id = 'fc-decryptor-styles';
    styleEl = style;
    style.textContent = `
        *, *::before, *::after {
            corner-shape: round !important;
        }
        .fc-orig-hidden {
            display: none !important;
        }
        tr.fc-hidden-row {
            display: none !important;
        }
        html, body, #page, .content.big, .box.small {
            background-color: #0b0f17 !important;
            color: #f1f5f9 !important;
        }
        .window.container {
            background-color: rgba(15, 23, 42, 0.75) !important;
            border: 1px solid rgba(255, 255, 255, 0.08) !important;
            border-radius: 10px !important;
            padding: 16px 24px !important;
            color: #f8fafc !important;
        }
        .window.container h2,
        .window.container p,
        .window.container small,
        tbody tr td,
        tbody tr td[title] {
            color: #cbd5e1 !important;
        }
        tbody tr,
        tbody tr td,
        tbody tr td[title] {
            font-weight: 500 !important;
            filter: none !important;
            backdrop-filter: none !important;
            -webkit-backdrop-filter: none !important;
            transition: background-color 0.14s ease, color 0.14s ease, text-shadow 0.14s ease !important;
        }
        tbody tr > td {
            background-color: rgba(15, 23, 42, 0.65) !important;
            border-bottom: 1px solid rgba(255, 255, 255, 0.06) !important;
        }
        tbody tr > td:first-child {
            border-left: 4px solid transparent !important;
            transition: border-color 0.14s ease, background-color 0.14s ease, box-shadow 0.14s ease !important;
        }
        td a.button.download::after,
        td a.button.download::before {
            content: none !important;
            display: none !important;
        }
        a.external_link,
        td[title] span a,
        td[title] small {
            color: #fbbf24 !important;
            font-size: 11px !important;
            font-weight: 700 !important;
            opacity: 1 !important;
            letter-spacing: 0.3px !important;
            text-decoration: none !important;
            display: inline-block !important;
            margin-top: 2px !important;
            text-shadow: 0 1px 2px rgba(0, 0, 0, 0.8) !important;
        }
        tbody tr:hover a.external_link,
        tbody tr.fc-row-pinned a.external_link {
            color: #fde68a !important;
            text-decoration: underline !important;
        }
        table {
            border-collapse: separate !important;
            border-spacing: 0 !important;
        }
        #page, #box_content, .box_small, .div_window_container,
        .content.big, .box.small, .window.container,
        .window.container.mostonline, table, thead, tbody, tr, td {
            overflow: visible !important;
            clip-path: none !important;
            contain: none !important;
        }
        tbody tr {
            position: relative !important;
            cursor: pointer;
        }

        /* 60 FPS Hover & Selected/Pinned Row: Zero-Reflow Bold via text-shadow */
        tbody tr:hover > td,
        tbody tr:hover > td[title] {
            background-color: rgba(56, 189, 248, 0.065) !important;
            color: #ffffff !important;
            font-weight: 500 !important;
            text-shadow: 0 0 0.55px #ffffff, 0 0 0.55px rgba(255, 255, 255, 0.7) !important;
        }
        tbody tr:hover > td:first-child {
            border-left: 4px solid #38bdf8 !important;
        }

        tbody tr.fc-row-pinned > td,
        tbody tr.fc-row-pinned > td[title] {
            background-color: rgba(250, 204, 21, 0.09) !important;
            color: #ffffff !important;
            font-weight: 500 !important;
            text-shadow: 0 0 0.55px #ffffff, 0 0 0.55px rgba(255, 255, 255, 0.7) !important;
        }
        tbody tr.fc-row-pinned > td:first-child {
            border-left: 4px solid #facc15 !important;
            box-shadow: inset 3px 0 8px -2px rgba(250, 204, 21, 0.45) !important;
        }

        tbody tr.fc-episode-start > td {
            border-top: 2px solid rgba(255, 255, 255, 0.12) !important;
        }

        /* 14x14px Native-Sized Status Icons: Green Circle vs Red Triangle */
        html[data-fc-skip-offline="true"] tbody tr.fc-row-offline > td {
            opacity: 0.62;
        }
        td.status {
            text-align: center !important;
            vertical-align: middle !important;
            width: 28px !important;
        }
        .fc-icon-online {
            display: block !important;
            width: 14px !important;
            height: 14px !important;
            margin: 0 auto !important;
            border-radius: 50% !important;
            background-color: #22c55e !important;
            border: 1px solid rgba(0, 0, 0, 0.25) !important;
            box-shadow: 0 0 6px rgba(34, 197, 94, 0.35) !important;
        }
        .fc-icon-offline {
            display: block !important;
            width: 15px !important;
            height: 15px !important;
            margin: 0 auto !important;
            filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.5)) !important;
        }

        td.fc-action-cell {
            position: relative !important;
            padding: 6px 10px !important;
            white-space: nowrap !important;
            text-align: right !important;
        }
        .fc-btn-base {
            display: inline-flex;
            align-items: center !important;
            justify-content: center !important;
            border-radius: 6px !important;
            box-sizing: border-box !important;
            user-select: none !important;
            font-variant-numeric: tabular-nums !important;
            transition: background-color 0.2s cubic-bezier(0.4, 0, 0.2, 1),
                        border-color 0.2s cubic-bezier(0.4, 0, 0.2, 1),
                        color 0.18s ease,
                        transform 0.16s cubic-bezier(0.4, 0, 0.2, 1),
                        box-shadow 0.18s ease,
                        filter 0.18s ease !important;
            text-align: center !important;
            font-family: inherit !important;
        }
        .fc-btn-base:not(:disabled):hover {
            filter: brightness(1.13) !important;
            transform: translateY(-1px) !important;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.35) !important;
        }
        .fc-btn-base:not(:disabled):active {
            transform: translateY(0) scale(0.98) !important;
            filter: brightness(0.96) !important;
        }
        .fc-main-btn,
        .container table a.fc-main-btn {
            flex-direction: column !important;
            height: 40px !important;
            width: 142px !important;
            min-width: 142px !important;
            max-width: 142px !important;
            padding: 2px 12px !important;
            text-decoration: none !important;
            color: #ffffff !important;
            text-shadow: 0 1px 3px rgba(0, 0, 0, 0.6) !important;
            border: none !important;
            line-height: 1.2 !important;
            opacity: 1 !important;
        }
        .fc-main-btn .fc-dl-top {
            font-size: 11px !important;
            font-weight: 600 !important;
            color: #ffffff !important;
            opacity: 1 !important;
        }
        .fc-main-btn .fc-dl-host {
            font-size: 12px !important;
            font-weight: 800 !important;
            color: #ffffff !important;
            opacity: 1 !important;
            white-space: nowrap !important;
            overflow: hidden !important;
            text-overflow: ellipsis !important;
            max-width: 125px !important;
        }
        @keyframes fcPulse {
            0% { opacity: 0.88; filter: brightness(0.96); }
            50% { opacity: 1; filter: brightness(1.2); }
            100% { opacity: 0.88; filter: brightness(0.96); }
        }
        .fc-main-resolving {
            animation: fcPulse 1.2s infinite ease-in-out !important;
        }
        .fc-side-slot {
            position: absolute !important;
            left: 100% !important;
            top: 50% !important;
            transform: translateY(-50%) !important;
            margin-left: 8px !important;
            display: inline-flex !important;
            z-index: 10 !important;
        }
        .fc-side-btn {
            height: 40px !important;
            line-height: 40px !important;
            border-radius: 6px !important;
            padding: 0 4px !important;
            width: 86px !important;
            min-width: 86px !important;
            max-width: 86px !important;
            cursor: pointer !important;
            font-size: 11.5px !important;
            font-weight: 600 !important;
            box-shadow: 0 2px 6px rgba(0,0,0,0.3) !important;
        }
        .fc-decrypt-single {
            background: linear-gradient(135deg, #4f46e5, #4338ca) !important;
            color: #ffffff !important;
            border: 1px solid #6366f1 !important;
        }
        .fc-decrypt-single:hover {
            background: linear-gradient(135deg, #6366f1, #4f46e5) !important;
            border-color: #818cf8 !important;
        }
        .fc-resolving-btn {
            background: #0f172a !important;
            color: #f59e0b !important;
            border: 1px dashed #d97706 !important;
            cursor: wait !important;
            letter-spacing: 2px !important;
            font-size: 14px !important;
            animation: fcPulse 1s infinite ease-in-out !important;
        }
        .fc-copy-btn {
            background: #0f231c !important;
            color: #6ee7b7 !important;
            border: 1px solid #059669 !important;
        }
        .fc-copy-btn:hover {
            background: #133328 !important;
            color: #a7f3d0 !important;
            border-color: #10b981 !important;
        }
        .fc-copy-btn.copied {
            background: #16a34a !important;
            border-color: #22c55e !important;
            color: #ffffff !important;
        }

        .fc-select {
            height: 36px;
            min-width: 190px;
            background: #1e293b;
            color: #f8fafc;
            border: 1px solid #334155;
            border-radius: 6px;
            padding: 0 10px;
            font-size: 12px;
            font-weight: 600;
            font-variant-numeric: tabular-nums;
            outline: none;
            cursor: pointer;
            transition: border-color 0.18s ease, background-color 0.18s ease;
        }
        .fc-select:hover {
            border-color: #475569;
            background: #243248;
        }
        .fc-status-pill {
            display: inline-flex !important;
            align-items: center !important;
            font-size: 11px !important;
            padding: 4px 10px !important;
            border-radius: 6px !important;
            background: #0f172a;
            color: #38bdf8;
            border: 1px solid #0284c7;
            font-weight: 600 !important;
            font-variant-numeric: tabular-nums !important;
            letter-spacing: 0.2px !important;
            white-space: nowrap !important;
            user-select: none !important;
            cursor: default !important;
            transition: all 0.22s ease;
        }
        #fc-native-toolbar {
            position: sticky !important;
            top: 0 !important;
            z-index: 9999 !important;
            display: flex !important;
            justify-content: space-between !important;
            align-items: center !important;
            width: 100% !important;
            box-sizing: border-box !important;
            margin: 15px 0 12px 0 !important;
            padding: 10px 14px !important;
            background: transparent !important;
            border: none !important;
            border-radius: 8px !important;
            box-shadow: 0 4px 20px rgba(0, 0, 0, 0.45) !important;
            font-family: system-ui, -apple-system, sans-serif !important;
            flex-wrap: wrap !important;
            gap: 10px !important;
        }
        #fc-native-toolbar::before {
            content: '' !important;
            position: absolute !important;
            inset: 0 !important;
            border-radius: inherit !important;
            background: rgba(11, 15, 23, 0.55) !important;
            backdrop-filter: blur(12px) !important;
            -webkit-backdrop-filter: blur(12px) !important;
            border: 1px solid rgba(255, 255, 255, 0.08) !important;
            box-sizing: border-box !important;
            z-index: -1 !important;
            pointer-events: none !important;
        }
        #fc-retry-all-btn {
            height: 36px;
            padding: 0 14px;
            background: #b45309;
            color: #fff;
            border: none;
            cursor: pointer;
            font-size: 12px;
            font-weight: 600;
            display: none !important;
        }
        #fc-retry-all-btn:hover:not(:disabled) {
            background: #d97706 !important;
        }

        /* =====================================================================
           SEPARATE DECRYPT BUTTON (INDIGO HOLD FILL + CRISP WHITE HOLD TEXT!)
           ===================================================================== */
        #fc-decrypt-btn {
            position: relative !important;
            overflow: hidden !important;
            height: 36px !important;
            width: 156px !important;
            min-width: 156px !important;
            max-width: 156px !important;
            padding: 0 12px !important;
            font-size: 12px !important;
            font-weight: 600 !important;
            cursor: pointer !important;
        }
        #fc-decrypt-btn.state-ready {
            background: linear-gradient(135deg, #4f46e5, #4338ca) !important;
            color: #ffffff !important;
            border: 1px solid #6366f1 !important;
        }
        #fc-decrypt-btn.state-ready:hover {
            background: linear-gradient(135deg, #6366f1, #4f46e5) !important;
        }
        #fc-decrypt-btn.state-running {
            background: #1e1b4b !important;
            color: #a5b4fc !important;
            border: 1px dashed #6366f1 !important;
            cursor: wait !important;
        }
        /* Completed State: Clean Dark Slate with Soft Cyan-Emerald Border */
        #fc-decrypt-btn.state-completed {
            background: #131c2e !important;
            color: #cbd5e1 !important;
            border: 1px solid #334155 !important;
            cursor: pointer !important;
        }
        #fc-decrypt-btn.state-completed:hover {
            background: #1e293b !important;
            border-color: #6366f1 !important;
            color: #ffffff !important;
        }
        /* While holding: crisp white text + Indigo border matching the fill bar! */
        #fc-decrypt-btn.state-completed.is-holding {
            color: #ffffff !important;
            border-color: #818cf8 !important;
            text-shadow: 0 1px 2px rgba(0, 0, 0, 0.65) !important;
        }
        /* Indigo-Violet Hold Fill Bar (matches the ⚡ Decrypt button color!) */
        #fc-decrypt-hold-fill {
            position: absolute !important;
            left: 0 !important;
            top: 0 !important;
            bottom: 0 !important;
            width: 100% !important;
            min-width: 0 !important;
            padding: 0 !important;
            margin: 0 !important;
            border: none !important;
            border-radius: 0 !important;
            background: linear-gradient(90deg, #4f46e5, #6366f1) !important;
            transform-origin: left center !important;
            transform: scaleX(0) !important;
            z-index: 1 !important;
            pointer-events: none !important;
        }
        #fc-decrypt-label {
            position: relative !important;
            z-index: 2 !important;
            pointer-events: none !important;
            background: transparent !important;
            padding: 0 !important;
            margin: 0 !important;
            min-width: 0 !important;
            border: none !important;
            color: inherit !important;
            font-size: 12px !important;
            font-weight: 700 !important;
            white-space: nowrap !important;
        }

        /* =====================================================================
           SEPARATE COPY LINKS BUTTON (FIXED 168PX WIDTH)
           ===================================================================== */
        #fc-copy-btn {
            height: 36px !important;
            width: 168px !important;
            min-width: 168px !important;
            max-width: 168px !important;
            padding: 0 12px !important;
            font-size: 12px !important;
            font-weight: 600 !important;
            white-space: nowrap !important;
            border: none;
        }
        #fc-copy-btn.fc-enabled {
            background: #16a34a !important;
            color: #ffffff !important;
            border: 1px solid #22c55e !important;
            cursor: pointer !important;
        }
        #fc-copy-btn.fc-enabled:hover {
            background: #15803d !important;
        }
        #fc-copy-btn.fc-disabled {
            background: #1e293b !important;
            color: #64748b !important;
            border: 1px solid #334155 !important;
            cursor: not-allowed !important;
            filter: none !important;
            transform: none !important;
            box-shadow: none !important;
        }

        /* Settings Gear Button & Viewport-Safe Floating Popover */
        #fc-settings-btn {
            height: 36px;
            padding: 0 12px;
            background: linear-gradient(135deg, rgba(14, 116, 144, 0.34), rgba(30, 58, 138, 0.34)) !important;
            color: #e0f2fe !important;
            border: 1px solid rgba(56, 189, 248, 0.42) !important;
            box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.08);
            cursor: pointer;
            font-size: 12px;
            font-weight: 600;
            gap: 6px;
        }
        #fc-settings-btn:hover {
            background: linear-gradient(135deg, rgba(14, 116, 144, 0.52), rgba(30, 58, 138, 0.52)) !important;
            border-color: rgba(56, 189, 248, 0.75) !important;
            color: #ffffff !important;
        }
        #fc-settings-btn.active {
            background: rgba(56, 189, 248, 0.24) !important;
            border-color: #38bdf8 !important;
            color: #ffffff !important;
            box-shadow: 0 0 12px rgba(56, 189, 248, 0.28) !important;
        }
        #fc-settings-btn .fc-settings-icon {
            width: 14px !important;
            height: 14px !important;
            flex-shrink: 0 !important;
            stroke: #38bdf8 !important;
            stroke-width: 2 !important;
            stroke-linecap: round !important;
            stroke-linejoin: round !important;
            fill: none !important;
            transition: transform 0.24s cubic-bezier(0.4, 0, 0.2, 1), stroke 0.18s ease !important;
        }
        #fc-settings-btn:hover .fc-settings-icon,
        #fc-settings-btn.active .fc-settings-icon {
            stroke: #7dd3fc !important;
        }
        #fc-settings-btn.active .fc-settings-icon {
            transform: rotate(45deg) !important;
        }
        #fc-settings-btn span {
            padding: 0 !important;
            margin: 0 !important;
            line-height: normal !important;
            opacity: 1 !important;
            background: transparent !important;
        }
        #fc-update-pill {
            height: 36px;
            padding: 0 12px;
            background: rgba(245, 158, 11, 0.15);
            color: #fbbf24;
            border: 1px solid #f59e0b;
            cursor: pointer;
            font-size: 11.5px;
            font-weight: 700;
            text-decoration: none !important;
            display: none;
            gap: 5px;
            box-shadow: 0 0 12px rgba(245, 158, 11, 0.2);
        }
        #fc-update-pill:hover {
            background: rgba(245, 158, 11, 0.28) !important;
            color: #fde68a !important;
            border-color: #fbbf24 !important;
        }
        #fc-debug-copy-btn {
            height: 36px;
            padding: 0 12px;
            background: #3b0764;
            color: #e9d5ff;
            border: 1px solid #7e22ce;
            cursor: pointer;
            font-size: 11.5px;
            font-weight: 600;
            display: none;
        }
        #fc-settings-popover {
            display: none;
            position: fixed !important;
            top: 0;
            left: 0;
            width: 320px !important;
            max-width: calc(100vw - 20px) !important;
            box-sizing: border-box !important;
            overflow-y: auto !important;
            overflow-x: hidden !important;
            overscroll-behavior: contain !important;
            text-align: left !important;
            background: rgba(11, 15, 23, 0.55) !important;
            backdrop-filter: blur(12px) !important;
            -webkit-backdrop-filter: blur(12px) !important;
            border: 1px solid rgba(255, 255, 255, 0.12) !important;
            border-radius: 10px !important;
            padding: 14px !important;
            box-shadow: 0 12px 32px rgba(0, 0, 0, 0.75) !important;
            z-index: 2147483645 !important;
            font-family: system-ui, -apple-system, sans-serif !important;
            color: #f1f5f9 !important;
            scrollbar-width: thin !important;
            scrollbar-color: #3b4d63 #111b29 !important;
        }
        #fc-settings-popover::-webkit-scrollbar {
            width: 6px !important;
        }
        #fc-settings-popover::-webkit-scrollbar-track {
            background: #111b29 !important;
        }
        #fc-settings-popover::-webkit-scrollbar-thumb {
            border-radius: 6px !important;
            background: #3b4d63 !important;
        }
        #fc-settings-popover.open {
            display: block !important;
        }
        .fc-set-header {
            font-size: 12.5px;
            font-weight: 700;
            color: #38bdf8;
            margin-bottom: 10px;
            padding-bottom: 6px;
            border-bottom: 1px solid rgba(255, 255, 255, 0.08);
            display: flex;
            justify-content: space-between;
            align-items: center;
            white-space: nowrap;
        }
        .fc-set-row {
            display: flex;
            justify-content: space-between;
            align-items: center;
            padding: 7px 0;
            font-size: 12px;
            border-bottom: 1px solid rgba(255, 255, 255, 0.04);
        }
        .fc-set-row:last-child {
            border-bottom: none;
        }
        .fc-set-label {
            display: flex;
            flex-direction: column;
            align-items: start;
            gap: 2px;
        }
        .fc-set-label span {
            font-weight: 600;
            color: #e2e8f0;
        }
        .fc-set-label small {
            font-size: 10.5px;
            color: #94a3b8;
        }
        .fc-set-select {
            height: 28px;
            background: #1e293b;
            color: #f8fafc;
            border: 1px solid #475569;
            border-radius: 5px;
            padding: 0 8px;
            font-size: 11.5px;
            font-weight: 600;
            cursor: pointer;
        }
        .fc-toggle-switch {
            position: relative;
            width: 38px;
            height: 20px;
            background: #334155;
            border-radius: 20px;
            cursor: pointer;
            transition: background 0.2s;
            flex-shrink: 0;
        }
        .fc-toggle-switch.on {
            background: #10b981;
        }
        .fc-toggle-switch::after {
            content: '';
            position: absolute;
            top: 2px;
            left: 2px;
            width: 16px;
            height: 16px;
            background: #ffffff;
            border-radius: 50%;
            transition: transform 0.2s;
        }
        .fc-toggle-switch.on::after {
            transform: translateX(18px);
        }
        .fc-set-footer {
            margin-top: 10px;
            padding-top: 10px;
            border-top: 1px solid rgba(255, 255, 255, 0.08);
        }
        #fc-restore-defaults-btn {
            position: relative !important;
            overflow: hidden !important;
            width: 100% !important;
            height: 32px !important;
            padding: 0 12px !important;
            font-size: 11.5px !important;
            font-weight: 600 !important;
            border-radius: 6px !important;
            transition: background-color 0.55s cubic-bezier(0.4, 0, 0.2, 1),
                        border-color 0.55s cubic-bezier(0.4, 0, 0.2, 1),
                        color 0.55s ease,
                        box-shadow 0.55s ease !important;
        }
        #fc-restore-defaults-btn.state-default {
            background: rgba(30, 41, 59, 0.65) !important;
            color: #94a3b8 !important;
            border: 1px solid rgba(71, 85, 105, 0.75) !important;
            cursor: default !important;
            filter: none !important;
            transform: none !important;
            box-shadow: none !important;
        }
        #fc-restore-defaults-btn.state-restored {
            background: #16a34a !important;
            color: #ffffff !important;
            border: 1px solid #22c55e !important;
            box-shadow: 0 0 14px rgba(34, 197, 94, 0.45) !important;
            cursor: default !important;
            filter: none !important;
            transform: none !important;
        }
        #fc-restore-defaults-btn.state-modified {
            background: #131c2e !important;
            color: #cbd5e1 !important;
            border: 1px solid #334155 !important;
            cursor: pointer !important;
        }
        #fc-restore-defaults-btn.state-modified:hover {
            background: #1e293b !important;
            border-color: #6366f1 !important;
            color: #ffffff !important;
        }
        #fc-restore-defaults-btn.state-modified.is-holding {
            color: #ffffff !important;
            border-color: #818cf8 !important;
            text-shadow: 0 1px 2px rgba(0, 0, 0, 0.65) !important;
        }
        #fc-restore-hold-fill {
            position: absolute !important;
            left: 0 !important;
            top: 0 !important;
            bottom: 0 !important;
            width: 100% !important;
            background: linear-gradient(90deg, #4f46e5, #6366f1) !important;
            transform-origin: left center !important;
            transform: scaleX(0) !important;
            z-index: 1 !important;
            pointer-events: none !important;
        }
        #fc-restore-label {
            position: relative !important;
            z-index: 2 !important;
            pointer-events: none !important;
            color: inherit !important;
            font-size: 11.5px !important;
            font-weight: 700 !important;
            white-space: nowrap !important;
        }

        /* =====================================================================
           UNIFIED TOAST NOTIFICATION & CAPTCHA OVERLAY (MATCHING DESIGN!)
           ===================================================================== */
        #fc-float-toast,
        #fc-captcha-overlay {
            position: fixed !important;
            bottom: 20px !important;
            right: 20px !important;
            z-index: 2147483647 !important;
            width: 350px !important;
            max-width: calc(100vw - 32px) !important;
            padding: 13px 16px 16px 16px !important;
            background: rgba(15, 23, 42, 0.96) !important;
            backdrop-filter: blur(12px) !important;
            -webkit-backdrop-filter: blur(12px) !important;
            border-radius: 10px !important;
            box-shadow: 0 10px 30px rgba(0, 0, 0, 0.75) !important;
            font-family: system-ui, -apple-system, sans-serif !important;
            display: flex !important;
            align-items: center !important;
            gap: 12px !important;
            color: #f1f5f9 !important;
            overflow: hidden !important;
            box-sizing: border-box !important;
        }
        #fc-float-toast {
            opacity: 0 !important;
            transform: translateY(10px) !important;
            pointer-events: none !important;
            transition: opacity 0.2s ease, transform 0.2s ease !important;
        }
        #fc-float-toast.visible {
            opacity: 1 !important;
            transform: translateY(0) !important;
            pointer-events: auto !important;
        }
        #fc-float-toast.toast-info,
        #fc-captcha-overlay {
            border: 1px solid #38bdf8 !important;
            border-left: 4px solid #38bdf8 !important;
        }
        #fc-float-toast.toast-success {
            border: 1px solid #10b981 !important;
            border-left: 4px solid #10b981 !important;
        }
        #fc-float-toast.toast-warn {
            border: 1px solid #818cf8 !important;
            border-left: 4px solid #6366f1 !important;
        }
        .fc-toast-icon {
            font-size: 16px !important;
            line-height: 1 !important;
            flex-shrink: 0 !important;
        }
        .fc-toast-body,
        .fc-captcha-text {
            display: flex !important;
            flex-direction: column !important;
            gap: 3px !important;
            text-align: left !important;
            flex: 1 !important;
        }
        .fc-toast-title,
        .fc-captcha-title {
            font-size: 12.5px !important;
            font-weight: 700 !important;
            color: #38bdf8 !important;
        }
        #fc-float-toast.toast-success .fc-toast-title {
            color: #34d399 !important;
        }
        #fc-float-toast.toast-warn .fc-toast-title {
            color: #a5b4fc !important;
        }
        .fc-toast-sub,
        .fc-captcha-sub {
            font-size: 11.5px !important;
            line-height: 1.35 !important;
            color: #cbd5e1 !important;
        }
        .fc-toast-close,
        #fc-captcha-close {
            background: rgba(255, 255, 255, 0.06) !important;
            border: 1px solid rgba(255, 255, 255, 0.1) !important;
            border-radius: 6px !important;
            color: #94a3b8 !important;
            width: 24px !important;
            height: 24px !important;
            display: inline-flex !important;
            align-items: center !important;
            justify-content: center !important;
            font-size: 13px !important;
            font-weight: 700 !important;
            cursor: pointer !important;
            padding: 0 !important;
            line-height: 1 !important;
            flex-shrink: 0 !important;
            align-self: center !important;
            transition: all 0.15s ease !important;
        }
        .fc-toast-close:hover,
        #fc-captcha-close:hover {
            background: rgba(255, 255, 255, 0.15) !important;
            color: #ffffff !important;
        }
        .fc-toast-progress-track {
            position: absolute !important;
            left: 0 !important;
            right: 0 !important;
            bottom: 0 !important;
            height: 3.5px !important;
            background: rgba(255, 255, 255, 0.08) !important;
        }
        .fc-toast-progress-bar {
            height: 100% !important;
            width: 100% !important;
            background: #38bdf8 !important;
        }
        #fc-float-toast.toast-success .fc-toast-progress-bar {
            background: #10b981 !important;
        }
        #fc-float-toast.toast-warn .fc-toast-progress-bar {
            background: #6366f1 !important;
        }

        .fc-captcha-spinner {
            width: 18px;
            height: 18px;
            border: 2.5px solid rgba(56, 189, 248, 0.25);
            border-top-color: #38bdf8;
            border-radius: 50%;
            animation: fcSpin 0.9s linear infinite;
            flex-shrink: 0;
        }
        @keyframes fcSpin {
            to { transform: rotate(360deg); }
        }

        /* =====================================================================
           "WHAT'S NEW" RELEASE NOTES GLASSMORPHIC MODAL DIALOG
           ===================================================================== */
        #fc-update-modal-overlay {
            position: fixed !important;
            inset: 0 !important;
            z-index: 2147483646 !important;
            background: rgba(4, 8, 16, 0.42) !important;
            display: none !important;
            align-items: center !important;
            justify-content: center !important;
            padding: 20px !important;
            box-sizing: border-box !important;
            font-family: system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif !important;
        }
        #fc-update-modal-overlay.open {
            display: flex !important;
        }
        .fc-update-modal-card {
            display: flex !important;
            flex-direction: column !important;
            width: 660px !important;
            max-width: 100% !important;
            max-height: calc(100vh - 40px) !important;
            overflow: hidden !important;
            background: rgba(11, 15, 23, 0.58) !important;
            backdrop-filter: blur(18px) saturate(140%) !important;
            -webkit-backdrop-filter: blur(18px) saturate(140%) !important;
            border: 1px solid rgba(255, 255, 255, 0.16) !important;
            border-radius: 14px !important;
            box-shadow: 0 24px 60px rgba(0, 0, 0, 0.72), inset 0 1px 0 rgba(255, 255, 255, 0.08) !important;
            color: #e6eef8 !important;
            text-align: left !important;
            box-sizing: border-box !important;
            animation: fcModalIn 0.16s cubic-bezier(0.16, 1, 0.3, 1) !important;
        }
        @keyframes fcModalIn {
            from { opacity: 0; transform: translateY(8px) scale(0.985); }
            to { opacity: 1; transform: translateY(0) scale(1); }
        }
        .fc-update-modal-header {
            flex-shrink: 0 !important;
            display: flex !important;
            align-items: center !important;
            justify-content: space-between !important;
            gap: 14px !important;
            padding: 16px 22px !important;
            border-bottom: 1px solid rgba(255, 255, 255, 0.1) !important;
            background: rgba(15, 23, 42, 0.35) !important;
        }
        .fc-update-modal-title-wrap {
            display: flex !important;
            flex-direction: column !important;
            gap: 5px !important;
            min-width: 0 !important;
        }
        .fc-update-modal-title {
            margin: 0 !important;
            font-size: 16.5px !important;
            font-weight: 700 !important;
            color: #f8fafc !important;
            letter-spacing: 0.1px !important;
            display: flex !important;
            align-items: center !important;
            gap: 8px !important;
        }
        .fc-update-modal-title span.fc-star {
            color: #fbbf24 !important;
        }
        .fc-update-modal-meta {
            display: flex !important;
            align-items: center !important;
            flex-wrap: wrap !important;
            gap: 10px !important;
            font-size: 12.5px !important;
            color: #94a3b8 !important;
        }
        .fc-update-ver-badge {
            display: inline-flex !important;
            align-items: center !important;
            padding: 2.5px 9px !important;
            border-radius: 6px !important;
            background: rgba(56, 189, 248, 0.16) !important;
            border: 1px solid rgba(56, 189, 248, 0.38) !important;
            color: #38bdf8 !important;
            font-size: 12px !important;
            font-weight: 700 !important;
            font-variant-numeric: tabular-nums !important;
        }
        .fc-update-modal-close {
            background: rgba(255, 255, 255, 0.08) !important;
            border: 1px solid rgba(255, 255, 255, 0.14) !important;
            border-radius: 7px !important;
            color: #cbd5e1 !important;
            width: 32px !important;
            height: 32px !important;
            display: inline-flex !important;
            align-items: center !important;
            justify-content: center !important;
            font-size: 15px !important;
            font-weight: 700 !important;
            cursor: pointer !important;
            padding: 0 !important;
            flex-shrink: 0 !important;
            transition: all 0.15s ease !important;
        }
        .fc-update-modal-close:hover {
            background: rgba(255, 255, 255, 0.18) !important;
            color: #ffffff !important;
        }

        /* Middle "What's New" Scrollable Body (Matches Toolbar Popup Scrollbar) */
        .fc-update-modal-body {
            flex: 1 1 auto !important;
            overflow-y: auto !important;
            overflow-x: hidden !important;
            overscroll-behavior: contain !important;
            padding: 18px 22px !important;
            font-size: 13.5px !important;
            line-height: 1.58 !important;
            color: #e2e8f0 !important;
            scrollbar-width: thin !important;
            scrollbar-color: #3b4d63 #111b29 !important;
        }
        .fc-update-modal-body::-webkit-scrollbar {
            width: 6px !important;
        }
        .fc-update-modal-body::-webkit-scrollbar-track {
            background: #111b29 !important;
        }
        .fc-update-modal-body::-webkit-scrollbar-thumb {
            border-radius: 6px !important;
            background: #3b4d63 !important;
        }
        .fc-update-subhead {
            margin: 0 0 12px 0 !important;
            font-size: 14.5px !important;
            font-weight: 700 !important;
            color: #38bdf8 !important;
            letter-spacing: 0.2px !important;
        }
        .fc-update-subhead:not(:first-child) {
            margin-top: 16px !important;
        }
        .fc-update-para {
            margin: 0 0 12px 0 !important;
            color: #cbd5e1 !important;
            font-size: 13.5px !important;
        }
        .fc-update-list {
            margin: 0 !important;
            padding-left: 0 !important;
            list-style: none !important;
            color: #e2e8f0 !important;
        }
        .fc-update-list li {
            margin-bottom: 11px !important;
            color: #cbd5e1 !important;
            line-height: 1.56 !important;
        }
        .fc-update-list li:last-child {
            margin-bottom: 0 !important;
        }
        .fc-update-list strong,
        .fc-update-para strong {
            color: #f8fafc !important;
            font-weight: 600 !important;
        }
        .fc-update-code {
            display: inline-block !important;
            padding: 0 5px !important;
            margin: 0 1px !important;
            background: rgba(148, 163, 184, 0.14) !important;
            border: 1px solid rgba(148, 163, 184, 0.22) !important;
            border-radius: 4px !important;
            color: #e2e8f0 !important;
            font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace !important;
            font-size: 12px !important;
            font-weight: 500 !important;
            line-height: 1.35 !important;
        }
        .fc-update-state-box {
            display: flex !important;
            flex-direction: column !important;
            align-items: center !important;
            justify-content: center !important;
            gap: 12px !important;
            padding: 28px 20px !important;
            border-radius: 10px !important;
            background: rgba(15, 23, 42, 0.55) !important;
            border: 1px solid rgba(148, 176, 205, 0.2) !important;
            text-align: center !important;
            color: #e2e8f0 !important;
        }
        .fc-update-state-box.is-error {
            border-color: rgba(245, 158, 11, 0.45) !important;
            background: rgba(245, 158, 11, 0.1) !important;
        }
        .fc-update-state-title {
            font-size: 14.5px !important;
            font-weight: 700 !important;
            color: #fbbf24 !important;
        }
        .fc-update-state-sub {
            font-size: 13px !important;
            color: #cbd5e1 !important;
            max-width: 480px !important;
            line-height: 1.5 !important;
        }
        .fc-update-retry-btn {
            height: 34px !important;
            padding: 0 14px !important;
            background: rgba(245, 158, 11, 0.2) !important;
            color: #fbbf24 !important;
            border: 1px solid rgba(245, 158, 11, 0.55) !important;
            border-radius: 7px !important;
            font-size: 12.5px !important;
            font-weight: 700 !important;
            cursor: pointer !important;
        }
        .fc-update-retry-btn:hover {
            background: rgba(245, 158, 11, 0.32) !important;
            color: #fde68a !important;
        }

        /* Bottom Download & Quick Update Section */
        .fc-update-modal-footer {
            flex-shrink: 0 !important;
            display: flex !important;
            flex-direction: column !important;
            gap: 13px !important;
            padding: 16px 22px 18px 22px !important;
            border-top: 1px solid rgba(255, 255, 255, 0.1) !important;
            background: rgba(15, 23, 42, 0.42) !important;
        }
        .fc-update-tip-box {
            padding: 11px 14px !important;
            background: rgba(15, 23, 42, 0.55) !important;
            border: 1px solid rgba(56, 189, 248, 0.28) !important;
            border-left: 4px solid #38bdf8 !important;
            border-radius: 8px !important;
            font-size: 13px !important;
            line-height: 1.55 !important;
            color: #cbd5e1 !important;
        }
        .fc-update-tip-box strong {
            color: #f8fafc !important;
        }
        .fc-update-actions {
            display: flex !important;
            align-items: center !important;
            justify-content: flex-end !important;
            gap: 10px !important;
        }
        .fc-update-later-btn {
            height: 40px !important;
            padding: 0 18px !important;
            background: rgba(51, 65, 85, 0.52) !important;
            color: #e2e8f0 !important;
            border: 1px solid rgba(148, 176, 205, 0.28) !important;
            border-radius: 8px !important;
            font-size: 13px !important;
            font-weight: 600 !important;
            cursor: pointer !important;
        }
        .fc-update-later-btn:hover {
            background: rgba(71, 85, 105, 0.72) !important;
            color: #ffffff !important;
        }
        .fc-update-download-cta {
            flex: 1 !important;
            height: 40px !important;
            padding: 0 18px !important;
            background: linear-gradient(135deg, #4f46e5, #4338ca) !important;
            color: #ffffff !important;
            border: 1px solid #6366f1 !important;
            border-radius: 8px !important;
            font-size: 13.5px !important;
            font-weight: 700 !important;
            text-decoration: none !important;
            box-shadow: 0 4px 14px rgba(79, 70, 229, 0.35) !important;
        }
        .fc-update-download-cta:hover {
            background: linear-gradient(135deg, #6366f1, #4f46e5) !important;
            border-color: #818cf8 !important;
            color: #ffffff !important;
        }
    `;

    // ------------------------------------------------------------------------
    // 2. FLOATING CAPTCHA OVERLAY BANNER
    // ------------------------------------------------------------------------
    let captchaOverlayDismissed = false;

    function renderCaptchaWaitingBox() {
        if (isTornDown || !document.body || captchaOverlayDismissed || document.getElementById('fc-captcha-overlay')) return;
        const isCaptchaPage = !!document.querySelector('form#cform, .protection') ||
            (document.body && document.body.innerText.includes('Security Check'));
        if (!isCaptchaPage) return;

        // Non-destructively hide trap ads on Captcha page so teardown restores them cleanly
        document.querySelectorAll('a[href*="/Link/"], a[target="_blank"]').forEach(a => {
            const href = (a.getAttribute('href') || '').toLowerCase();
            if (!href.includes('cutcaptcha') && !href.includes('cloudflare')) {
                a.classList.add('fc-orig-hidden');
            }
        });

        const overlay = document.createElement('div');
        overlay.id = 'fc-captcha-overlay';
        overlay.innerHTML = `
            <div class="fc-captcha-spinner"></div>
            <div class="fc-captcha-text">
                <div class="fc-captcha-title">🛡️ Waiting for Captcha...</div>
                <div class="fc-captcha-sub">Fake ads & popups blocked. Solve the Captcha to load the decryptor.</div>
            </div>
            <button id="fc-captcha-close" type="button" title="Close overlay">✕</button>
        `;
        document.body.appendChild(overlay);

        const closeEl = document.getElementById('fc-captcha-close');
        if (closeEl) {
            closeEl.addEventListener('click', () => {
                captchaOverlayDismissed = true;
                overlay.remove();
            });
        }
    }

    function removeCaptchaWaitingBox() {
        const b = document.getElementById('fc-captcha-overlay');
        if (b) b.remove();
    }

    // ------------------------------------------------------------------------
    // 3. INITIALIZATION LOOP (MULTI-TABLE SAFE)
    // ------------------------------------------------------------------------
    function findDownloadTable() {
        const candidates = document.querySelectorAll('.window.container table, .box.small table, table');
        for (let i = 0; i < candidates.length; i++) {
            const tbl = candidates[i];
            if (tbl.querySelector('td.status, td[title], a[href*="/Link/"], a.button.download, button.download')) {
                return tbl;
            }
        }
        return null;
    }

    async function initTracker() {
        if (isTornDown || !isExtensionContextValid()) {
            return;
        }

        const targetTable = findDownloadTable();
        if (!targetTable) {
            renderCaptchaWaitingBox();
            initTimerId = setTimeout(initTracker, 350);
            return;
        }

        initTimerId = null;
        await loadSettings();
        if (isTornDown || !isExtensionContextValid()) {
            return;
        }

        removeCaptchaWaitingBox();
        if (targetTable.dataset.fcInitialized) return;
        targetTable.dataset.fcInitialized = 'true';
        startScript(targetTable);
    }
    // ------------------------------------------------------------------------
    // 4. MAIN CONTAINER ENGINE
    // ------------------------------------------------------------------------
    function startScript(targetTable) {
        if (isTornDown) return;

        const MAX_RETRIES = 3;
        const MAX_AUTO_RETRY_PASSES = 2;
        const RESOLVED_CACHE_KEY = `fc_resolved_cache:${window.location.pathname}${window.location.search}`;

        function loadResolvedCache() {
            try {
                const raw = sessionStorage.getItem(RESOLVED_CACHE_KEY);
                const parsed = raw ? JSON.parse(raw) : {};
                return parsed && typeof parsed === 'object' ? parsed : {};
            } catch (e) {
                return {};
            }
        }

        function saveResolvedCacheEntry(rawHref, finalUrl) {
            if (!rawHref || !finalUrl) return;
            try {
                const cache = loadResolvedCache();
                cache[rawHref] = finalUrl;
                sessionStorage.setItem(RESOLVED_CACHE_KEY, JSON.stringify(cache));
            } catch (e) { }
        }

        function removeResolvedCacheEntries(rawHrefs) {
            try {
                const cache = loadResolvedCache();
                let changed = false;
                rawHrefs.forEach((href) => {
                    if (href in cache) {
                        delete cache[href];
                        changed = true;
                    }
                });
                if (changed) {
                    sessionStorage.setItem(RESOLVED_CACHE_KEY, JSON.stringify(cache));
                }
            } catch (e) { }
        }

        // Non-destructively hide non-download rows so turning OFF restores them identically
        targetTable.querySelectorAll('tbody tr, tr').forEach(row => {
            const hasDownloadAction = row.querySelector('a[href*="/Link/"], a.button.download, button.download');
            if (!hasDownloadAction && row.querySelector('td')) {
                row.classList.add('fc-hidden-row');
            }
        });

        function normalizeHostDomain(rawHost) {
            let h = (rawHost || '').toLowerCase().trim().split(':')[0].replace(/^www\./, '');
            if (h === 'rg.to' || h.endsWith('.rg.to') || h.includes('rapidgator')) return 'rapidgator.net';
            if (h === 'ddl.to' || h.endsWith('.ddl.to') || h.includes('ddownload')) return 'ddownload.com';
            if (h.includes('mega.co.nz') || h.includes('mega.nz') || h === 'mega') return 'mega.nz';
            if (h.includes('1fichier')) return '1fichier.com';
            if (h.includes('pixeldrain')) return 'pixeldrain.com';
            if (h.includes('katfile')) return 'katfile.com';
            if (h.includes('nitroflare') || h === 'nitro.download') return 'nitroflare.com';
            if (h.includes('turbobit') || h === 'turb.to' || h === 'tbit.to') return 'turbobit.net';
            if (h.includes('hitfile') || h === 'hil.to') return 'hitfile.net';
            if (h.includes('gofile')) return 'gofile.io';
            if (h.includes('mediafire')) return 'mediafire.com';
            if (h.includes('krakenfiles')) return 'krakenfiles.com';
            if (h.includes('send.cm') || h.includes('send.now')) return 'send.cm';
            if (h.includes('fikper')) return 'fikper.com';
            if (h.includes('keep2share') || h.includes('k2s.cc')) return 'k2s.cc';
            if (h.includes('buzzheavier')) return 'buzzheavier.com';
            if (h.includes('vikingfile')) return 'vikingfile.com';
            return h || 'other';
        }

        function cleanHostName(rawHost) {
            if (rawHost === '__all__') return 'All Hosts';
            if (rawHost === 'pixeldrain-cdn') return 'CDN Pixeldrain';
            const base = rawHost.split('.')[0];
            return base.charAt(0).toUpperCase() + base.slice(1);
        }

        function resolveBaseHostKey(selectedVal) {
            if (selectedVal === 'pixeldrain-cdn') {
                return Object.keys(hostRegistry).find(h => h.includes('pixeldrain')) || selectedVal;
            }
            return selectedVal;
        }

        function parseHostFromRow(row) {
            const extLink = row.querySelector('a.external_link, td[title] span a');
            if (extLink) {
                const linkText = (extLink.textContent || '').trim().toLowerCase();
                if (linkText) return linkText;
                try {
                    return new URL(extLink.getAttribute('href')).hostname.replace('www.', '').toLowerCase();
                } catch (e) { }
            }
            const rowText = (row.textContent || '').toLowerCase();
            if (rowText.includes('mega')) return 'mega.nz';
            if (rowText.includes('pixeldrain')) return 'pixeldrain.com';
            if (rowText.includes('buzzheavier')) return 'buzzheavier.com';
            if (rowText.includes('vikingfile')) return 'vikingfile.com';
            if (rowText.includes('send.now')) return 'send.now';
            if (rowText.includes('terabytez')) return 'terabytez.org';
            if (rowText.includes('filestore')) return 'filestore.me';
            if (rowText.includes('datanodes')) return 'datanodes.to';
            if (rowText.includes('fuckingfast')) return 'fuckingfast.co';
            return 'Other';
        }

        function isRowOnline(row) {
            const statusTd = row.querySelector('td.status');
            if (statusTd) {
                if (statusTd.querySelector('i.offline, .offline, [class*="offline"], [title*="offline" i], .status_2')) {
                    return false;
                }
                if (/\boffline\b/i.test(statusTd.className)) {
                    return false;
                }
            }
            return true;
        }

        function applyShapeStatusIcon(row, online) {
            const statusTd = row.querySelector('td.status');
            if (!statusTd) return;
            Array.from(statusTd.children).forEach(ch => {
                if (!ch.classList.contains('fc-injected')) {
                    ch.classList.add('fc-orig-hidden');
                }
            });
            if (online) {
                const dot = document.createElement('span');
                dot.className = 'fc-icon-online fc-injected';
                dot.title = 'Online';
                statusTd.appendChild(dot);
            } else {
                const svgNS = 'http://www.w3.org/2000/svg';
                const svg = document.createElementNS(svgNS, 'svg');
                svg.setAttribute('class', 'fc-icon-offline fc-injected');
                svg.setAttribute('viewBox', '0 0 16 16');
                svg.setAttribute('role', 'img');
                svg.setAttribute('aria-label', 'Offline');
                const svgTitle = document.createElementNS(svgNS, 'title');
                svgTitle.textContent = 'Offline';
                svg.appendChild(svgTitle);
                const poly = document.createElementNS(svgNS, 'polygon');
                poly.setAttribute('points', '8,1.5 15,14.5 1,14.5');
                poly.setAttribute('fill', '#ef4444');
                poly.setAttribute('stroke', 'rgba(0,0,0,0.35)');
                poly.setAttribute('stroke-width', '1');
                poly.setAttribute('stroke-linejoin', 'round');
                svg.appendChild(poly);
                statusTd.appendChild(svg);
            }
        }

        function getHostColor(host) {
            const h = host.toLowerCase();
            if (h.includes('mega')) return '#dc2626';
            if (h.includes('pixeldrain')) return '#0284c7';
            if (h.includes('akirabox')) return '#4f46e5';
            if (h.includes('buzzheavier')) return '#ea580c';
            if (h.includes('fileq')) return '#7c3aed';
            if (h.includes('send')) return '#059669';
            if (h.includes('datanodes')) return '#0d9488';
            if (h.includes('fuckingfast')) return '#db2777';
            if (h.includes('filestore')) return '#2563eb';
            if (h.includes('terabytez')) return '#9333ea';
            if (h.includes('gofile')) return '#16a34a';
            if (h.includes('1fichier')) return '#f97316';
            if (h.includes('rapidgator')) return '#e11d48';
            if (h.includes('katfile') || h.includes('vikingfile')) return '#0891b2';

            const vibrantPalette = [
                '#dc2626', '#db2777', '#9333ea', '#7c3aed',
                '#4f46e5', '#2563eb', '#0284c7', '#0891b2',
                '#0d9488', '#059669', '#ea580c', '#e11d48'
            ];
            let hash = 0;
            for (let i = 0; i < h.length; i++) {
                hash = h.charCodeAt(i) + ((hash << 5) - hash);
            }
            return vibrantPalette[Math.abs(hash) % vibrantPalette.length];
        }

        const validRows = targetTable.querySelectorAll('tr');
        const hostRegistry = {};
        const allRowTasks = [];
        let lastEpisodeKey = '';

        validRows.forEach((row, idx) => {
            if (row.classList.contains('fc-hidden-row')) return;
            const linkElem = row.querySelector('a[href*="/Link/"], a.button.download, button.download');
            if (!linkElem) return;

            let rawHref = linkElem.getAttribute('href');
            if (!rawHref) {
                for (const el of [row, linkElem, ...row.querySelectorAll('*')]) {
                    for (const attr of Array.from(el.attributes || [])) {
                        const m = (attr.value || '').match(/(?:https?:\/\/[^'"\s]+)?\/Link\/[A-Za-z0-9]+\.html/i);
                        if (m) { rawHref = m[0]; break; }
                    }
                    if (rawHref) break;
                }
            }
            if (!rawHref) return;

            const titleTd = row.querySelector('td[title]');
            const rawTitle = titleTd ? (titleTd.getAttribute('title') || '').trim() : '';
            const isPlaceholderTitle = !rawTitle || rawTitle.toLowerCase() === 'undefined' || rawTitle.toLowerCase() === 'n/a';

            if (!isPlaceholderTitle) {
                const epMatch = rawTitle.match(/S\d+E\d+/i);
                const epKey = epMatch ? epMatch[0].toUpperCase() : rawTitle;
                if (epKey && epKey !== lastEpisodeKey) {
                    row.classList.add('fc-episode-start');
                    lastEpisodeKey = epKey;
                }
            }

            const online = isRowOnline(row);
            if (!online) {
                row.classList.add('fc-row-offline');
            }
            applyShapeStatusIcon(row, online);

            row.addEventListener('click', (e) => {
                if (isTornDown || e.target.closest('a, button, select')) return;
                const sel = window.getSelection ? window.getSelection().toString().trim() : '';
                if (sel.length > 0) return;
                document.querySelectorAll('tr.fc-row-pinned').forEach(r => {
                    if (r !== row) r.classList.remove('fc-row-pinned');
                });
                row.classList.toggle('fc-row-pinned');
            }, { signal: abortController.signal });

            const host = parseHostFromRow(row);
            const displayName = cleanHostName(host);

            if (!hostRegistry[host]) {
                hostRegistry[host] = {
                    total: 0,
                    completed: 0,
                    items: [],
                    color: getHostColor(host),
                    isRunning: false
                };
            }

            // Non-destructively hide native Download button/link & tag original class once on the DOM element
            const cell = linkElem.closest('td');
            const origClass = cell.getAttribute('class');
            if (!cell.hasAttribute('data-fc-orig-class')) {
                cell.setAttribute('data-fc-orig-class', origClass === null ? '__none__' : origClass);
            }
            Array.from(cell.children).forEach(ch => {
                if (!ch.classList.contains('fc-injected')) {
                    ch.classList.add('fc-orig-hidden');
                }
            });
            cell.classList.add('fc-action-cell');

            const mainBtn = document.createElement('a');
            mainBtn.className = 'fc-btn-base fc-main-btn fc-injected';
            mainBtn.style.background = hostRegistry[host].color;
            mainBtn.innerHTML = `
                <span class="fc-dl-top">Download</span>
                <span class="fc-dl-host">(${displayName})</span>
            `;
            mainBtn.href = rawHref;
            mainBtn.target = '_blank';
            cell.appendChild(mainBtn);

            const sideSlot = document.createElement('div');
            sideSlot.className = 'fc-side-slot fc-injected';
            cell.appendChild(sideSlot);

            const itemObj = {
                rowIndex: idx,
                url: new URL(rawHref, window.location.origin).href,
                rawHref: rawHref,
                finalUrl: null,
                cnlUrl: null,
                forceManualOnce: false,
                host: host,
                displayName: displayName,
                isOnline: online,
                mainBtn: mainBtn,
                sideSlot: sideSlot,
                isResolving: false,
                isFailed: false,
                autoRetriesLeft: MAX_AUTO_RETRY_PASSES
            };

            mainBtn.addEventListener('click', () => {
                if (isTornDown) return;
                if (!itemObj.finalUrl && !itemObj.isResolving) {
                    itemObj.autoRetriesLeft = MAX_AUTO_RETRY_PASSES;
                    enqueueTasks([itemObj]);
                }
            });
            mainBtn.addEventListener('auxclick', (e) => {
                if (isTornDown) return;
                if (e.button === 1 && !itemObj.finalUrl && !itemObj.isResolving) {
                    itemObj.autoRetriesLeft = MAX_AUTO_RETRY_PASSES;
                    enqueueTasks([itemObj]);
                }
            });

            renderSingleDecryptBtn(itemObj);

            hostRegistry[host].total++;
            hostRegistry[host].items.push(itemObj);
            allRowTasks.push(itemObj);
        });

        const hostList = Object.keys(hostRegistry);
        dlog('INIT_SCAN', `Parsed ${allRowTasks.length} links across ${hostList.length} hosts`, hostList);

        // --------------------------------------------------------------------
        // 5. TOP TOOLBAR
        // --------------------------------------------------------------------
        const staleToolbar = document.getElementById('fc-native-toolbar');
        if (staleToolbar) staleToolbar.remove();
        const stalePopover = document.getElementById('fc-settings-popover');
        if (stalePopover) stalePopover.remove();

        let extVersion = '1.2.0';
        try {
            if (isExtensionContextValid() && chrome.runtime.getManifest) {
                extVersion = chrome.runtime.getManifest().version || '1.2.0';
            }
        } catch (e) { }

        const toolbar = document.createElement('div');
        toolbar.id = 'fc-native-toolbar';
        toolbar.innerHTML = `
            <div id="fc-left-controls" style="display: flex; gap: 8px; align-items: center; flex-wrap: wrap;">
                <span id="fc-mode-badge" class="fc-status-pill">Detecting...</span>

                <button id="fc-settings-btn" type="button" class="fc-btn-base" aria-haspopup="dialog" aria-expanded="false" aria-controls="fc-settings-popover">
                    <svg class="fc-settings-icon" viewBox="0 0 24 24" aria-hidden="true">
                        <path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" />
                        <circle cx="12" cy="12" r="3" />
                    </svg>
                    <span>Settings</span>
                </button>

                <a id="fc-update-pill" target="_blank" rel="noopener noreferrer" class="fc-btn-base" title="New version available! Click to download & replace your extension folder.">★ Update Available ↗</a>
                <button id="fc-debug-copy-btn" type="button" class="fc-btn-base">📋 Copy Log (0)</button>
                <button id="fc-retry-all-btn" type="button" class="fc-btn-base">↻ Retry Failed (0)</button>
            </div>

            <div id="fc-right-controls" style="display: ${hostList.length > 0 ? 'flex' : 'none'}; gap: 8px; align-items: center; flex-wrap: wrap; margin-left: auto;">
                <select id="fc-host-select" class="fc-select"></select>

                <button id="fc-decrypt-btn" type="button" class="fc-btn-base state-ready">
                    <div id="fc-decrypt-hold-fill"></div>
                    <div id="fc-decrypt-label">⚡ Decrypt All</div>
                </button>

                <button id="fc-copy-btn" disabled type="button" class="fc-btn-base fc-disabled">Copy Links</button>
            </div>
        `;
        targetTable.parentNode.insertBefore(toolbar, targetTable);

        const settingsPopover = document.createElement('div');
        settingsPopover.id = 'fc-settings-popover';
        settingsPopover.setAttribute('role', 'dialog');
        settingsPopover.setAttribute('aria-label', 'Decryptor Settings');
        settingsPopover.innerHTML = `
            <div class="fc-set-header">
                <span>⚡ Decryptor Settings</span>
                <small style="color:#94a3b8;font-weight:500;">v${extVersion}</small>
            </div>

            <div class="fc-set-row">
                <div class="fc-set-label">
                    <span>Concurrency (Max 4)</span>
                    <small>Default 2x to avoid rate limits</small>
                </div>
                <select id="fc-set-concurrency" class="fc-set-select">
                    <option value="1">1x (Safe)</option>
                    <option value="2">2x (Default)</option>
                    <option value="3">3x (Fast)</option>
                    <option value="4">4x (Max)</option>
                </select>
            </div>

            <div class="fc-set-row">
                <div class="fc-set-label">
                    <span>Auto-Decrypt on Select</span>
                    <small>Decrypt when you pick a host in dropdown</small>
                </div>
                <div id="fc-set-autoselect" class="fc-toggle-switch"></div>
            </div>

            <div class="fc-set-row">
                <div class="fc-set-label">
                    <span>Instant CNL Decryption</span>
                    <small>AES-128 Click'n'Load when available</small>
                </div>
                <div id="fc-set-cnl" class="fc-toggle-switch"></div>
            </div>

            <div class="fc-set-row">
                <div class="fc-set-label">
                    <span>Skip Offline Links</span>
                    <small>Dim &amp; skip offline rows in batch decrypt</small>
                </div>
                <div id="fc-set-skip-offline" class="fc-toggle-switch"></div>
            </div>

            <div class="fc-set-row">
                <div class="fc-set-label">
                    <span>Auto-Copy Host Links</span>
                    <small>Copy to clipboard when host finishes</small>
                </div>
                <div id="fc-set-autocopy" class="fc-toggle-switch"></div>
            </div>

            <div class="fc-set-row">
                <div class="fc-set-label">
                    <span>Check for Updates</span>
                    <small>Notify when a new release is on GitHub</small>
                </div>
                <div id="fc-set-updates" class="fc-toggle-switch"></div>
            </div>

            <div class="fc-set-row">
                <div class="fc-set-label">
                    <span>Debug Logging Mode</span>
                    <small>F12 Console logs + Copy Log button</small>
                </div>
                <div id="fc-set-debug" class="fc-toggle-switch"></div>
            </div>

            <div class="fc-set-row">
                <div class="fc-set-label">
                    <span>Ad &amp; Popup Shield</span>
                    <small>Block ads, popups &amp; audio (disable if conflicting)</small>
                </div>
                <div id="fc-set-blockads" class="fc-toggle-switch"></div>
            </div>

            <div class="fc-set-footer">
                <button id="fc-restore-defaults-btn" type="button" class="fc-btn-base state-default">
                    <div id="fc-restore-hold-fill"></div>
                    <div id="fc-restore-label">✓ Default Settings Active</div>
                </button>
            </div>
        `;
        (document.body || document.documentElement).appendChild(settingsPopover);

        const modeBadge = document.getElementById('fc-mode-badge');
        const retryAllBtn = document.getElementById('fc-retry-all-btn');
        const updatePill = document.getElementById('fc-update-pill');
        debugCopyBtn = document.getElementById('fc-debug-copy-btn');

        const settingsBtn = document.getElementById('fc-settings-btn');
        const setConcurrency = document.getElementById('fc-set-concurrency');
        const setAutoSelect = document.getElementById('fc-set-autoselect');
        const setCnl = document.getElementById('fc-set-cnl');
        const setSkipOffline = document.getElementById('fc-set-skip-offline');
        const setAutoCopy = document.getElementById('fc-set-autocopy');
        const setUpdates = document.getElementById('fc-set-updates');
        const setDebug = document.getElementById('fc-set-debug');
        const setBlockAds = document.getElementById('fc-set-blockads');
        const restoreDefaultsBtn = document.getElementById('fc-restore-defaults-btn');
        const restoreHoldFill = document.getElementById('fc-restore-hold-fill');
        const restoreLabel = document.getElementById('fc-restore-label');

        const hostSelect = document.getElementById('fc-host-select');
        const decryptBtn = document.getElementById('fc-decrypt-btn');
        const decryptHoldFill = document.getElementById('fc-decrypt-hold-fill');
        const decryptLabel = document.getElementById('fc-decrypt-label');
        const copyBtn = document.getElementById('fc-copy-btn');

        let isHoldingRestore = false;
        let restoreHoldStart = 0;
        let restoreHoldAnim = null;
        let restoreHoldTriggered = false;
        let restoreFeedbackLockUntil = 0;

        function setRestoreBarScale(ratio) {
            const clamped = Math.max(0, Math.min(1, ratio));
            restoreHoldFill.style.setProperty('transform', `scaleX(${clamped})`, 'important');
        }

        function syncSettingsUI() {
            if (isTornDown) return;
            setConcurrency.value = String(settings.concurrency || 2);
            setAutoSelect.classList.toggle('on', Boolean(settings.autoDecryptOnSelect));
            setCnl.classList.toggle('on', Boolean(settings.instantCnl));
            setSkipOffline.classList.toggle('on', Boolean(settings.skipOffline));
            if (document.documentElement) {
                if (settings.skipOffline) {
                    document.documentElement.dataset.fcSkipOffline = 'true';
                } else {
                    delete document.documentElement.dataset.fcSkipOffline;
                }
            }
            setAutoCopy.classList.toggle('on', Boolean(settings.autoCopy));
            setUpdates.classList.toggle('on', Boolean(settings.checkForUpdates));
            setDebug.classList.toggle('on', Boolean(settings.debugMode));
            if (setBlockAds) {
                setBlockAds.classList.toggle('on', Boolean(settings.blockAds));
            }
            if (!settings.checkForUpdates && updatePill) {
                updatePill.style.display = 'none';
                const openModal = document.getElementById('fc-update-modal-overlay');
                if (openModal) openModal.classList.remove('open');
            }
            debugCopyBtn.style.display = settings.debugMode ? 'inline-flex' : 'none';
            if (settings.debugMode) {
                debugCopyBtn.textContent = `📋 Copy Log (${debugEntries.length})`;
            }

            if (!isHoldingRestore && restoreDefaultsBtn) {
                setRestoreBarScale(0);
                restoreDefaultsBtn.classList.remove('is-holding');
                const isModified = hasSettingsDiff(settings, DEFAULT_SETTINGS);
                if (isModified) {
                    restoreFeedbackLockUntil = 0;
                    restoreDefaultsBtn.disabled = false;
                    restoreDefaultsBtn.className = 'fc-btn-base state-modified';
                    restoreDefaultsBtn.dataset.state = 'modified';
                    restoreLabel.textContent = '↺ Restore Default Settings';
                    restoreDefaultsBtn.title = 'Click & hold for 2 seconds to restore default settings';
                } else if (Date.now() < restoreFeedbackLockUntil) {
                    restoreDefaultsBtn.disabled = true;
                    restoreDefaultsBtn.className = 'fc-btn-base state-restored';
                    restoreDefaultsBtn.dataset.state = 'default';
                    restoreLabel.textContent = '✓ Defaults Restored!';
                    restoreDefaultsBtn.title = 'Default settings have been restored';
                } else {
                    restoreDefaultsBtn.disabled = true;
                    restoreDefaultsBtn.className = 'fc-btn-base state-default';
                    restoreDefaultsBtn.dataset.state = 'default';
                    restoreLabel.textContent = '✓ Default Settings Active';
                    restoreDefaultsBtn.title = 'All settings are currently at their recommended defaults';
                }
            }
        }
        syncSettingsUI();

        onSettingsExternalSync = (prevSettings, nextSettings) => {
            if (isTornDown) return;
            syncSettingsUI();
            if (prevSettings.blockAds !== nextSettings.blockAds) {
                setShieldActive(Boolean(nextSettings.blockAds));
            }
            if (prevSettings.instantCnl !== nextSettings.instantCnl) {
                handleCnlToggleChange();
            }
            if (prevSettings.concurrency !== nextSettings.concurrency) {
                updateModeBadgeAndControls();
                spawnWorkersIfNeeded();
            }
            if (!prevSettings.checkForUpdates && nextSettings.checkForUpdates) {
                checkExtensionUpdate(false);
            }
        };

        const POPOVER_GAP = 8;
        const POPOVER_VIEWPORT_MARGIN = 10;
        const POPOVER_MIN_HEIGHT = 100;
        let isSettingsOpen = false;
        let popoverRepositionRaf = null;

        function positionSettingsPopover() {
            if (isTornDown || !isSettingsOpen || !settingsPopover.isConnected) return;
            const btnRect = settingsBtn.getBoundingClientRect();

            // Auto-close if anchor button is hidden or scrolled completely out of the viewport
            if (
                (btnRect.width === 0 && btnRect.height === 0) ||
                btnRect.bottom <= 0 ||
                btnRect.top >= window.innerHeight
            ) {
                closeSettingsPopover();
                return;
            }

            const desiredTop = Math.round(btnRect.bottom + POPOVER_GAP);
            const rawSpaceBelow = Math.floor(window.innerHeight - desiredTop - POPOVER_VIEWPORT_MARGIN);
            const maxHeight = Math.max(POPOVER_MIN_HEIGHT, rawSpaceBelow);
            const maxTop = Math.max(
                POPOVER_VIEWPORT_MARGIN,
                window.innerHeight - maxHeight - POPOVER_VIEWPORT_MARGIN
            );
            const top = Math.min(desiredTop, maxTop);

            const popoverWidth = settingsPopover.offsetWidth || 320;
            const maxLeft = Math.max(
                POPOVER_VIEWPORT_MARGIN,
                window.innerWidth - popoverWidth - POPOVER_VIEWPORT_MARGIN
            );
            const left = Math.round(Math.max(POPOVER_VIEWPORT_MARGIN, Math.min(btnRect.left, maxLeft)));

            settingsPopover.style.setProperty('top', `${top}px`, 'important');
            settingsPopover.style.setProperty('left', `${left}px`, 'important');
            settingsPopover.style.setProperty('max-height', `${maxHeight}px`, 'important');
        }

        function schedulePopoverReposition() {
            if (isTornDown || !isSettingsOpen || popoverRepositionRaf !== null) return;
            popoverRepositionRaf = requestAnimationFrame(() => {
                popoverRepositionRaf = null;
                positionSettingsPopover();
            });
        }

        function closeSettingsPopover() {
            if (popoverRepositionRaf !== null) {
                cancelAnimationFrame(popoverRepositionRaf);
                popoverRepositionRaf = null;
            }
            window.removeEventListener('scroll', schedulePopoverReposition);
            window.removeEventListener('resize', schedulePopoverReposition);
            if (!isSettingsOpen) return;
            isSettingsOpen = false;
            settingsPopover.classList.remove('open');
            settingsBtn.classList.remove('active');
            settingsBtn.setAttribute('aria-expanded', 'false');
            if (isHoldingRestore) {
                cancelHoldRestore(false);
            }
        }

        function openSettingsPopover() {
            if (isTornDown || isSettingsOpen) return;
            isSettingsOpen = true;
            settingsPopover.classList.add('open');
            settingsBtn.classList.add('active');
            settingsBtn.setAttribute('aria-expanded', 'true');
            positionSettingsPopover();
            if (!isSettingsOpen) return;
            window.addEventListener('scroll', schedulePopoverReposition, { passive: true });
            window.addEventListener('resize', schedulePopoverReposition, { passive: true });
        }

        settingsBtn.addEventListener('click', (e) => {
            e.stopPropagation();
            if (isTornDown) return;
            if (isSettingsOpen) {
                closeSettingsPopover();
            } else {
                openSettingsPopover();
            }
        });

        document.addEventListener('pointerdown', (e) => {
            if (!isSettingsOpen) return;
            if (!settingsPopover.contains(e.target) && !settingsBtn.contains(e.target)) {
                closeSettingsPopover();
            }
        }, { signal: abortController.signal });

        document.addEventListener('keydown', (e) => {
            if (e.key === 'Escape' && isSettingsOpen) {
                closeSettingsPopover();
            }
        }, { signal: abortController.signal });

        document.addEventListener('visibilitychange', () => {
            if (document.hidden) {
                closeSettingsPopover();
                if (isHoldingRedecrypt) cancelHoldRedecrypt(false);
            }
        }, { signal: abortController.signal });

        window.addEventListener('blur', () => {
            closeSettingsPopover();
            if (isHoldingRedecrypt) cancelHoldRedecrypt(false);
        }, { signal: abortController.signal });

        setConcurrency.addEventListener('change', () => {
            settings.concurrency = Math.min(4, Math.max(1, parseInt(setConcurrency.value, 10) || 2));
            syncSettingsUI();
            saveSettings(`Concurrency set to ${settings.concurrency}x`);
            updateModeBadgeAndControls();
            spawnWorkersIfNeeded();
        });

        setAutoSelect.addEventListener('click', () => {
            settings.autoDecryptOnSelect = !settings.autoDecryptOnSelect;
            syncSettingsUI();
            saveSettings(`Auto-Decrypt on Select: ${settings.autoDecryptOnSelect ? 'ON' : 'OFF'}`);
        });

        setCnl.addEventListener('click', () => {
            settings.instantCnl = !settings.instantCnl;
            syncSettingsUI();
            saveSettings(`Instant CNL Decryption: ${settings.instantCnl ? 'ON' : 'OFF'}`);
            handleCnlToggleChange();
        });

        setSkipOffline.addEventListener('click', () => {
            settings.skipOffline = !settings.skipOffline;
            syncSettingsUI();
            saveSettings(`Skip Offline Links: ${settings.skipOffline ? 'ON' : 'OFF'}`);
        });

        setAutoCopy.addEventListener('click', () => {
            settings.autoCopy = !settings.autoCopy;
            syncSettingsUI();
            saveSettings(`Auto-Copy Host Links: ${settings.autoCopy ? 'ON' : 'OFF'}`);
        });

        setUpdates.addEventListener('click', () => {
            settings.checkForUpdates = !settings.checkForUpdates;
            syncSettingsUI();
            saveSettings(`Check for Updates: ${settings.checkForUpdates ? 'ON' : 'OFF'}`);
            if (settings.checkForUpdates) {
                checkExtensionUpdate(true);
            }
        });

        setDebug.addEventListener('click', () => {
            settings.debugMode = !settings.debugMode;
            syncSettingsUI();
            saveSettings(`Debug Logging Mode: ${settings.debugMode ? 'ON' : 'OFF'}`);
        });

        if (setBlockAds) {
            setBlockAds.addEventListener('click', () => {
                settings.blockAds = !settings.blockAds;
                syncSettingsUI();
                setShieldActive(Boolean(settings.blockAds));
                saveSettings(`Ad & Popup Shield: ${settings.blockAds ? 'ON' : 'OFF'}`);
            });
        }

        const RESTORE_HOLD_MS = 1800;

        function cancelHoldRestore(wasShortClick = false) {
            if (restoreHoldAnim) {
                cancelAnimationFrame(restoreHoldAnim);
                restoreHoldAnim = null;
            }
            if (isHoldingRestore) {
                isHoldingRestore = false;
                restoreDefaultsBtn.classList.remove('is-holding');
                setRestoreBarScale(0);
                syncSettingsUI();
                if (!isTornDown && wasShortClick && !restoreHoldTriggered) {
                    showToast(
                        'Hold to Restore Defaults',
                        'Click and hold "↺ Restore Default Settings" for 2 seconds to reset all settings.',
                        'warn',
                        5000
                    );
                }
            }
        }

        function tickRestoreHold() {
            if (isTornDown || !isHoldingRestore) {
                restoreHoldAnim = null;
                return;
            }
            const elapsed = performance.now() - restoreHoldStart;
            const ratio = Math.min(1, elapsed / RESTORE_HOLD_MS);
            setRestoreBarScale(ratio);

            if (ratio >= 1) {
                restoreHoldTriggered = true;
                isHoldingRestore = false;
                restoreDefaultsBtn.classList.remove('is-holding');
                setRestoreBarScale(0);

                const prevSettings = { ...settings };
                settings = normalizeSettings(DEFAULT_SETTINGS);
                restoreFeedbackLockUntil = Date.now() + 1600;
                syncSettingsUI();
                saveSettings();

                setTimeout(() => {
                    if (isTornDown) return;
                    restoreFeedbackLockUntil = 0;
                    syncSettingsUI();
                }, 1600);

                if (prevSettings.blockAds !== settings.blockAds) {
                    setShieldActive(Boolean(settings.blockAds));
                }
                if (prevSettings.instantCnl !== settings.instantCnl) {
                    handleCnlToggleChange();
                }
                if (prevSettings.concurrency !== settings.concurrency) {
                    updateModeBadgeAndControls();
                    spawnWorkersIfNeeded();
                }
                if (!prevSettings.checkForUpdates && settings.checkForUpdates) {
                    checkExtensionUpdate(false);
                }

                showToast(
                    'Default Settings Restored',
                    'All decryptor settings have been reset to their recommended defaults.',
                    'success',
                    5000
                );
                return;
            }
            restoreHoldAnim = requestAnimationFrame(tickRestoreHold);
        }

        restoreDefaultsBtn.addEventListener('pointerdown', (e) => {
            if (isTornDown || e.button !== 0) return;
            if (restoreDefaultsBtn.dataset.state === 'modified') {
                isHoldingRestore = true;
                restoreHoldTriggered = false;
                restoreHoldStart = performance.now();
                restoreDefaultsBtn.classList.add('is-holding');
                restoreLabel.textContent = 'Hold to Restore Defaults...';
                setRestoreBarScale(0.02);
                restoreHoldAnim = requestAnimationFrame(tickRestoreHold);
            }
        });

        restoreDefaultsBtn.addEventListener('pointerup', () => {
            if (isHoldingRestore) {
                const elapsed = performance.now() - restoreHoldStart;
                cancelHoldRestore(elapsed < RESTORE_HOLD_MS);
            }
        });

        restoreDefaultsBtn.addEventListener('pointerleave', () => {
            if (isHoldingRestore) {
                cancelHoldRestore(false);
            }
        });

        restoreDefaultsBtn.addEventListener('pointercancel', () => {
            if (isHoldingRestore) {
                cancelHoldRestore(false);
            }
        });

        // --------------------------------------------------------------------
        // CENTRALIZED UPDATE CHECKER & CHANGELOG MODAL (DELEGATED TO BG)
        // --------------------------------------------------------------------
        let latestDetectedVer = null;
        let cachedReleaseMeta = null; // { version, body, publishedAt, assetName, fetchError }
        let updateModalReqSeq = 0;

        function escapeHtmlSafe(str) {
            return String(str || '')
                .replace(/&/g, '&amp;')
                .replace(/</g, '&lt;')
                .replace(/>/g, '&gt;')
                .replace(/"/g, '&quot;')
                .replace(/'/g, '&#39;');
        }

        function formatInlineMarkdown(rawLine) {
            const cleaned = String(rawLine || '').replace(/\\([*`_~&[\]()#-])/g, '$1');
            const tokens = [];
            let tokenized = cleaned.replace(/`([^`]+)`/g, (_, codeText) => {
                const token = `%%FCTOK_${tokens.length}%%`;
                tokens.push(`<code class="fc-update-code">${escapeHtmlSafe(codeText)}</code>`);
                return token;
            });
            tokenized = tokenized.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/g, (_, label, href) => {
                const token = `%%FCTOK_${tokens.length}%%`;
                tokens.push(
                    `<a href="${escapeHtmlSafe(href)}" target="_blank" rel="noopener noreferrer" style="color:#38bdf8;text-decoration:underline;">${escapeHtmlSafe(label)}</a>`
                );
                return token;
            });

            let html = escapeHtmlSafe(tokenized);
            html = html.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
            tokens.forEach((tokHtml, idx) => {
                html = html.replace(`%%FCTOK_${idx}%%`, () => tokHtml);
            });
            return html;
        }

        function extractChangelogSection(rawBody) {
            if (!rawBody || typeof rawBody !== 'string') return '';
            const normalized = rawBody.replace(/\r\n/g, '\n');

            const markerMatch = normalized.match(/<!--\s*changelog[\s_-]*start\s*-->([\s\S]*?)<!--\s*changelog[\s_-]*end\s*-->/i);
            if (markerMatch && markerMatch[1] && markerMatch[1].trim()) {
                return markerMatch[1].trim();
            }

            const lines = normalized.split('\n');
            const extracted = [];
            let started = false;

            for (const rawLine of lines) {
                const trimmed = rawLine.trim().replace(/^\\+/, '');
                if (!started) {
                    if (/^#{2,4}\s+.*(what's new|key highlights|changelog|changes|features)/i.test(trimmed)) {
                        started = true;
                        extracted.push(trimmed);
                    }
                    continue;
                }
                if (
                    /^---+$/.test(trimmed) ||
                    /^#{2,4}\s+.*(downloads|quick start|installation|how to|sha-256|checksum)/i.test(trimmed) ||
                    /^\*\*Full Changelog\*\*/i.test(trimmed)
                ) {
                    break;
                }
                extracted.push(rawLine);
            }

            const joined = extracted.join('\n').trim();
            return joined || normalized.split(/\n---+\n/)[0].trim();
        }

        function renderChangelogHtml(rawBody) {
            const section = extractChangelogSection(rawBody);
            if (!section) return '';

            const lines = section.split('\n');
            let html = '';
            let inList = false;

            const closeList = () => {
                if (inList) {
                    html += '</ul>';
                    inList = false;
                }
            };

            for (const rawLine of lines) {
                const trimmed = rawLine.trim().replace(/^\\+/, '');
                if (!trimmed || /^<!--.*-->$/.test(trimmed)) continue;

                const headingMatch = trimmed.match(/^#{2,4}\s+(.+)$/);
                if (headingMatch) {
                    closeList();
                    html += `<div class="fc-update-subhead">${formatInlineMarkdown(headingMatch[1].trim())}</div>`;
                    continue;
                }

                const bulletMatch = trimmed.match(/^[-*]\s+(.+)$/);
                if (bulletMatch) {
                    if (!inList) {
                        html += '<ul class="fc-update-list">';
                        inList = true;
                    }
                    html += `<li>${formatInlineMarkdown(bulletMatch[1].trim())}</li>`;
                    continue;
                }

                closeList();
                html += `<p class="fc-update-para">${formatInlineMarkdown(trimmed)}</p>`;
            }

            closeList();
            return html;
        }

        function formatReleaseDate(isoStr) {
            if (!isoStr) return '';
            try {
                const d = new Date(isoStr);
                if (isNaN(d.getTime())) return '';
                return d.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' });
            } catch (e) {
                return '';
            }
        }

        async function fetchReleaseChangelog(remoteVer, forceNetwork = false) {
            if (!remoteVer) return { version: '', body: '', publishedAt: '', assetName: '', fetchError: 'Missing version' };

            if (
                !forceNetwork &&
                cachedReleaseMeta &&
                cachedReleaseMeta.version === remoteVer &&
                cachedReleaseMeta.body
            ) {
                return cachedReleaseMeta;
            }

            const res = await sendBgMessage({
                type: 'GET_RELEASE_CHANGELOG',
                remoteVer,
                forceNetwork: Boolean(forceNetwork)
            });

            if (res && res.ok && res.body) {
                cachedReleaseMeta = {
                    version: remoteVer,
                    body: res.body,
                    publishedAt: res.publishedAt || '',
                    assetName: res.assetName || '',
                    fetchError: null
                };
                return cachedReleaseMeta;
            }

            return {
                version: remoteVer,
                body: '',
                publishedAt: (res && res.publishedAt) || '',
                assetName: (res && res.assetName) || '',
                fetchError: (res && res.fetchError) || 'Could not load release notes from GitHub.'
            };
        }

        function ensureUpdateModalElement() {
            let modalOverlay = document.getElementById('fc-update-modal-overlay');
            if (modalOverlay) return modalOverlay;

            modalOverlay = document.createElement('div');
            modalOverlay.id = 'fc-update-modal-overlay';
            modalOverlay.setAttribute('role', 'dialog');
            modalOverlay.setAttribute('aria-modal', 'true');
            modalOverlay.setAttribute('aria-labelledby', 'fc-update-modal-title');
            modalOverlay.innerHTML = `
                <div class="fc-update-modal-card">
                    <div class="fc-update-modal-header">
                        <div class="fc-update-modal-title-wrap">
                            <h3 id="fc-update-modal-title" class="fc-update-modal-title">
                                <span class="fc-star">★</span>
                                <span id="fc-update-modal-heading">What's New</span>
                            </h3>
                            <div class="fc-update-modal-meta">
                                <span id="fc-update-ver-compare" class="fc-update-ver-badge">v${extVersion}</span>
                                <span id="fc-update-date-label"></span>
                            </div>
                        </div>
                        <button id="fc-update-modal-close" type="button" class="fc-update-modal-close" title="Close">✕</button>
                    </div>

                    <div id="fc-update-modal-body" class="fc-update-modal-body"></div>

                    <div class="fc-update-modal-footer">
                        <div class="fc-update-tip-box">
                            ${IS_FIREFOX
                    ? '💡 <strong>How to update on Firefox:</strong> Download <span id="fc-update-zip-slot"><strong>the release XPI</strong></span> from GitHub Assets, then open or drag the <strong>.xpi</strong> file into Firefox to install the update.'
                    : '💡 <strong>How to update:</strong> Download <span id="fc-update-zip-slot"><strong>the release ZIP</strong></span> from GitHub Assets, extract &amp; replace your extension folder, then click <strong>↻ Reload</strong> on your browser\'s Extensions page.'}
                        </div>
                        <div class="fc-update-actions">
                            <button id="fc-update-later-btn" type="button" class="fc-btn-base fc-update-later-btn">Maybe Later</button>
                            <a id="fc-update-github-cta" target="_blank" rel="noopener noreferrer" class="fc-btn-base fc-update-download-cta">
                                🚀 View Release &amp; Download on GitHub ↗
                            </a>
                        </div>
                    </div>
                </div>
            `;
            document.body.appendChild(modalOverlay);

            const closeModal = () => modalOverlay.classList.remove('open');
            modalOverlay.querySelector('#fc-update-modal-close').addEventListener('click', closeModal);
            modalOverlay.querySelector('#fc-update-later-btn').addEventListener('click', closeModal);
            modalOverlay.addEventListener('click', (e) => {
                if (e.target === modalOverlay) closeModal();
            });
            document.addEventListener('keydown', (e) => {
                if (e.key === 'Escape' && modalOverlay.classList.contains('open')) {
                    closeModal();
                }
            }, { signal: abortController.signal });

            return modalOverlay;
        }

        async function openUpdateModal(remoteVer, forceRetry = false) {
            if (isTornDown || !document.body || !remoteVer) return;
            const mySeq = ++updateModalReqSeq;
            const modalOverlay = ensureUpdateModalElement();
            const headingEl = modalOverlay.querySelector('#fc-update-modal-heading');
            const verCompareEl = modalOverlay.querySelector('#fc-update-ver-compare');
            const dateLabelEl = modalOverlay.querySelector('#fc-update-date-label');
            const bodyEl = modalOverlay.querySelector('#fc-update-modal-body');
            const zipSlotEl = modalOverlay.querySelector('#fc-update-zip-slot');
            const ctaEl = modalOverlay.querySelector('#fc-update-github-cta');

            const renderZipSlot = (name) => {
                if (!zipSlotEl) return;
                const validName = IS_FIREFOX
                    ? (name && /\.xpi$/i.test(name) ? name : '')
                    : (name && /\.zip$/i.test(name) ? name : '');
                if (validName) {
                    zipSlotEl.innerHTML = `<code class="fc-update-code">${escapeHtmlSafe(validName)}</code>`;
                } else {
                    zipSlotEl.innerHTML = IS_FIREFOX
                        ? '<strong>the release XPI</strong>'
                        : '<strong>the release ZIP</strong>';
                }
            };

            const releaseUrl = `https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v${remoteVer}`;
            headingEl.textContent = `What's New in v${remoteVer}`;
            verCompareEl.textContent = `v${extVersion} ➔ v${remoteVer}`;
            renderZipSlot(
                cachedReleaseMeta && cachedReleaseMeta.version === remoteVer
                    ? cachedReleaseMeta.assetName
                    : ''
            );
            ctaEl.href = releaseUrl;
            ctaEl.textContent = `🚀 Download v${remoteVer} on GitHub ↗`;

            bodyEl.innerHTML = `
                <div class="fc-update-state-box">
                    <div class="fc-captcha-spinner"></div>
                    <div class="fc-update-state-sub">Loading What's New changelog for v${escapeHtmlSafe(remoteVer)} from GitHub...</div>
                </div>
            `;
            modalOverlay.classList.add('open');

            const meta = await fetchReleaseChangelog(remoteVer, forceRetry);
            if (isTornDown || mySeq !== updateModalReqSeq || !modalOverlay.classList.contains('open')) return;

            renderZipSlot(meta.assetName);
            const formattedDate = formatReleaseDate(meta.publishedAt);
            dateLabelEl.textContent = formattedDate ? `Released ${formattedDate}` : 'GitHub Release';

            const renderedHtml = meta.body ? renderChangelogHtml(meta.body) : '';
            if (renderedHtml) {
                bodyEl.innerHTML = renderedHtml;
            } else {
                const reasonText = meta.fetchError || 'Could not parse changelog section from release notes.';
                bodyEl.innerHTML = `
                    <div class="fc-update-state-box is-error">
                        <div class="fc-update-state-title">⚠️ Could Not Load Changelog Preview</div>
                        <div class="fc-update-state-sub">
                            ${escapeHtmlSafe(reasonText)}<br>
                            You can retry loading the changelog below, or open the release page directly on GitHub.
                        </div>
                        <button id="fc-update-retry-fetch" type="button" class="fc-btn-base fc-update-retry-btn">↻ Retry Loading Changelog</button>
                    </div>
                `;
                const retryFetchBtn = bodyEl.querySelector('#fc-update-retry-fetch');
                if (retryFetchBtn) {
                    retryFetchBtn.addEventListener('click', () => openUpdateModal(remoteVer, true));
                }
            }
        }

        updatePill.addEventListener('click', (e) => {
            if (isTornDown || !latestDetectedVer) return;
            if (e.ctrlKey || e.metaKey || e.shiftKey) return;
            e.preventDefault();
            openUpdateModal(latestDetectedVer, false);
        });

        async function checkExtensionUpdate(forceCheck = false) {
            if (isTornDown || !settings.checkForUpdates || !isExtensionContextValid()) return;

            const res = await sendBgMessage({
                type: 'CHECK_FOR_UPDATES',
                forceCheck: Boolean(forceCheck)
            });
            if (isTornDown || !settings.checkForUpdates || !res || !res.ok) return;

            if (res.hasUpdate && res.latestVersion) {
                const remoteVer = res.latestVersion;
                latestDetectedVer = remoteVer;
                if (res.releaseNotes) {
                    cachedReleaseMeta = {
                        version: remoteVer,
                        body: res.releaseNotes,
                        publishedAt: res.publishedAt || '',
                        assetName: res.assetName || '',
                        fetchError: null
                    };
                }
                const releaseUrl = `https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v${remoteVer}`;
                updatePill.href = releaseUrl;
                updatePill.textContent = `★ Update v${remoteVer}`;
                updatePill.title = `Click to see What's New in v${remoteVer} & download update`;
                updatePill.style.display = 'inline-flex';

                if (res.freshlyDetected || forceCheck) {
                    showToast(
                        `★ Update Available (v${remoteVer})`,
                        `Click "★ Update v${remoteVer}" in the toolbar to view What's New & download the update.`,
                        'warn',
                        6000
                    );
                }
            }
        }

        checkExtensionUpdate(false);

        debugCopyBtn.addEventListener('click', () => {
            copyTextToClipboard(debugEntries.join('\n\n'));
            debugCopyBtn.textContent = '✓ Log Copied!';
            showToast('Debug Log Copied', `Copied ${debugEntries.length} sanitized log entries to clipboard.`, 'success', 5000);
            setTimeout(() => {
                if (isTornDown) return;
                debugCopyBtn.textContent = `📋 Copy Log (${debugEntries.length})`;
            }, 1500);
        });

        if (hostList.length > 1) {
            const optAll = document.createElement('option');
            optAll.value = '__all__';
            optAll.id = 'opt-host-__all__';
            optAll.textContent = `All Hosts (0/${allRowTasks.length})`;
            hostSelect.appendChild(optAll);
        }

        hostList.forEach(host => {
            const opt = document.createElement('option');
            opt.value = host;
            opt.id = `opt-host-${host.replace(/[^a-zA-Z0-9]/g, '_')}`;
            opt.textContent = `${cleanHostName(host)} (0/${hostRegistry[host].total})`;
            hostSelect.appendChild(opt);

            if (host.includes('pixeldrain')) {
                const optCdn = document.createElement('option');
                optCdn.value = 'pixeldrain-cdn';
                optCdn.id = 'opt-host-pixeldrain_cdn';
                optCdn.textContent = `CDN Pixeldrain (0/${hostRegistry[host].total})`;
                hostSelect.appendChild(optCdn);
            }
        });

        // --------------------------------------------------------------------
        // 6. ROW BUTTON RENDERERS
        // --------------------------------------------------------------------
        function renderSingleDecryptBtn(task) {
            if (isTornDown) return;
            task.sideSlot.innerHTML = '';
            const decBtn = document.createElement('button');
            decBtn.type = 'button';
            decBtn.className = 'fc-btn-base fc-side-btn fc-decrypt-single';
            decBtn.textContent = '⚡ Decrypt';

            decBtn.addEventListener('click', (e) => {
                e.preventDefault();
                e.stopPropagation();
                if (isTornDown || task.isResolving || task.finalUrl) return;
                task.autoRetriesLeft = MAX_AUTO_RETRY_PASSES;
                enqueueTasks([task]);
            });
            task.sideSlot.appendChild(decBtn);
        }

        function resetTaskToPending(task, forceManual = false) {
            if (isTornDown) return;
            if (task.finalUrl) {
                hostRegistry[task.host].completed = Math.max(0, hostRegistry[task.host].completed - 1);
            }
            task.finalUrl = null;
            task.isFailed = false;
            task.isResolving = false;
            task.forceManualOnce = forceManual;
            task.mainBtn.classList.remove('fc-main-resolving');
            task.mainBtn.href = task.rawHref;
            task.mainBtn.target = '_blank';
            task.mainBtn.style.background = hostRegistry[task.host].color;
            task.mainBtn.innerHTML = `
                <span class="fc-dl-top">Download</span>
                <span class="fc-dl-host">(${task.displayName})</span>
            `;
            renderSingleDecryptBtn(task);
        }

        function applySuccessToTask(task, finalUrl, persistToCache = false) {
            if (isTornDown) return;
            if (!task.finalUrl) {
                hostRegistry[task.host].completed++;
            }
            task.finalUrl = task.host.includes('pixeldrain') ? finalUrl.split('#')[0] : finalUrl;
            task.isFailed = false;
            task.autoRetriesLeft = 0;

            if (persistToCache) {
                saveResolvedCacheEntry(task.rawHref, task.finalUrl);
            }

            task.mainBtn.classList.remove('fc-main-resolving');
            task.mainBtn.href = task.finalUrl;
            task.mainBtn.target = '_blank';
            task.mainBtn.style.background = hostRegistry[task.host].color;
            task.mainBtn.innerHTML = `
                <span class="fc-dl-top">Download</span>
                <span class="fc-dl-host">(${task.displayName})</span>
            `;

            task.sideSlot.innerHTML = '';
            const singleCopy = document.createElement('button');
            singleCopy.type = 'button';
            singleCopy.className = 'fc-btn-base fc-side-btn fc-copy-btn';
            singleCopy.textContent = '📋 Copy';

            singleCopy.addEventListener('click', (e) => {
                e.preventDefault();
                e.stopPropagation();
                if (isTornDown) return;
                copyTextToClipboard(task.finalUrl);
                singleCopy.classList.add('copied');
                singleCopy.textContent = '✓ Copied';
                setTimeout(() => {
                    if (isTornDown) return;
                    singleCopy.classList.remove('copied');
                    singleCopy.textContent = '📋 Copy';
                }, 1500);
            });
            task.sideSlot.appendChild(singleCopy);
        }

        // --------------------------------------------------------------------
        // 7. PARALLEL ZERO-TAB INVISIBLE RESOLVER
        // --------------------------------------------------------------------
        async function resolveLinkInvisibleParallel(task) {
            if (isTornDown) return null;
            if (settings.instantCnl && task.cnlUrl && !task.forceManualOnce) {
                return task.cnlUrl;
            }
            task.forceManualOnce = false;

            const jobId = `${Date.now()}_${task.rowIndex}_${Math.random().toString(36).slice(2, 6)}`;
            const linkUrl = task.url;

            await sendBgMessage({
                type: 'START_JOB',
                jobId,
                linkUrl
            });
            if (isTornDown) return null;

            try {
                let goUrl = null;
                try {
                    const res1 = await fetch(linkUrl, {
                        method: 'GET',
                        credentials: 'include',
                        referrer: window.location.href
                    });
                    if (isTornDown) return null;
                    const html1 = await res1.text();
                    if (isTornDown) return null;
                    const goMatch = html1.match(/(?:https?:\/\/[^'"\s]+)?\/Go\/[A-Za-z0-9]+\.html/i);
                    if (goMatch) {
                        goUrl = new URL(goMatch[0], window.location.origin).href;
                        dlog('STEP1_GO_OK', `Row #${task.rowIndex} extracted /Go/ URL`);
                    }
                } catch (err1) {
                    dlog('STEP1_ERR', `Row #${task.rowIndex} /Link/ fetch error: ${err1.message}`);
                }

                if (isTornDown) return null;

                if (goUrl) {
                    await sendBgMessage({
                        type: 'BIND_GO_URL',
                        jobId,
                        goUrl,
                        refererUrl: linkUrl
                    });
                    if (isTornDown) return null;

                    try {
                        await fetch(goUrl, {
                            method: 'GET',
                            credentials: 'include',
                            redirect: 'manual',
                            referrer: linkUrl,
                            cache: 'no-store'
                        });
                        if (isTornDown) return null;
                        const resA = await sendBgMessage({
                            type: 'WAIT_JOB_RESULT',
                            jobId,
                            timeoutMs: 250
                        });
                        if (isTornDown) return null;
                        if (resA && resA.ok && resA.url) {
                            dlog('STEP2A_OK', `Row #${task.rowIndex} resolved via fast fetch 302`);
                            return resA.url;
                        }
                    } catch (e) { }
                }

                if (isTornDown || !document.body) return null;

                const iframeTarget = goUrl || linkUrl;
                const iframe = document.createElement('iframe');
                iframe.className = 'fc-resolver-iframe';
                iframe.style.cssText = 'width:0!important;height:0!important;border:0!important;position:fixed!important;left:-9999px!important;top:-9999px!important;opacity:0!important;pointer-events:none!important;';
                iframe.setAttribute('aria-hidden', 'true');
                iframe.src = iframeTarget;
                document.body.appendChild(iframe);

                try {
                    const resB = await sendBgMessage({
                        type: 'WAIT_JOB_RESULT',
                        jobId,
                        timeoutMs: 6500
                    });
                    if (isTornDown) return null;
                    if (resB && resB.ok && resB.url) {
                        dlog('STEP2B_OK', `Row #${task.rowIndex} resolved via hidden iframe`);
                        return resB.url;
                    }
                } finally {
                    try {
                        iframe.src = 'about:blank';
                        iframe.remove();
                    } catch (e) { }
                }

                return null;
            } finally {
                if (!isTornDown && isExtensionContextValid()) {
                    const endRes = await sendBgMessage({ type: 'END_JOB', jobId });
                    if (!isTornDown && endRes && endRes.logs && endRes.logs.length > 0) {
                        dlog('JOB_TRACE', `Row #${task.rowIndex} webRequest trace`, endRes.logs);
                    }
                }
            }
        }

        async function processTask(task) {
            if (isTornDown || task.isResolving || task.finalUrl) return;
            task.isResolving = true;
            task.isFailed = false;

            task.mainBtn.classList.add('fc-main-resolving');
            task.mainBtn.innerHTML = `
                <span class="fc-dl-top">Resolving...</span>
                <span class="fc-dl-host">...</span>
            `;

            task.sideSlot.innerHTML = '';
            const resolvingPill = document.createElement('button');
            resolvingPill.type = 'button';
            resolvingPill.disabled = true;
            resolvingPill.className = 'fc-btn-base fc-side-btn fc-resolving-btn';
            resolvingPill.textContent = '•••';
            task.sideSlot.appendChild(resolvingPill);

            let resolved = null;
            for (let attempt = 1; attempt <= MAX_RETRIES; attempt++) {
                if (isTornDown) return;
                resolved = await resolveLinkInvisibleParallel(task);
                if (isTornDown) return;
                if (resolved) break;
                if (attempt < MAX_RETRIES) {
                    await new Promise(r => setTimeout(r, 500));
                }
            }

            if (isTornDown) return;
            task.isResolving = false;
            task.mainBtn.classList.remove('fc-main-resolving');

            if (resolved) {
                const fromCnl = Boolean(settings.instantCnl && task.cnlUrl && resolved === task.cnlUrl);
                applySuccessToTask(task, resolved, !fromCnl);
            } else {
                task.isFailed = true;
                task.mainBtn.innerHTML = `
                    <span class="fc-dl-top">Failed</span>
                    <span class="fc-dl-host">(${task.displayName})</span>
                `;
                task.mainBtn.style.background = '#991b1b';

                task.sideSlot.innerHTML = '';
                const retryBtn = document.createElement('button');
                retryBtn.type = 'button';
                retryBtn.className = 'fc-btn-base fc-side-btn';
                retryBtn.textContent = '↻ Retry';
                retryBtn.style.background = '#eab308';
                retryBtn.style.color = '#000';

                retryBtn.addEventListener('click', (e) => {
                    e.preventDefault();
                    e.stopPropagation();
                    if (isTornDown || task.isResolving || task.finalUrl) return;
                    task.autoRetriesLeft = 0;
                    enqueueTasks([task]);
                });
                task.sideSlot.appendChild(retryBtn);
            }
            updateToolbarState();
        }

        // --------------------------------------------------------------------
        // 8. TRUE PARALLEL MULTI-WORKER QUEUE ENGINE
        // --------------------------------------------------------------------
        const globalQueue = [];
        let activeWorkers = 0;

        function spawnWorkersIfNeeded() {
            if (isTornDown || globalQueue.length === 0) return;
            const maxWorkers = Math.max(1, Math.min(4, parseInt(settings.concurrency, 10) || 2));
            const targetTotalWorkers = Math.min(maxWorkers, globalQueue.length + activeWorkers);
            const workersToSpawn = targetTotalWorkers - activeWorkers;
            for (let i = 0; i < workersToSpawn; i++) {
                queueWorker();
            }
        }

        async function queueWorker() {
            activeWorkers++;
            while (globalQueue.length > 0 && !isTornDown) {
                const maxWorkers = Math.max(1, Math.min(4, parseInt(settings.concurrency, 10) || 2));
                if (activeWorkers > maxWorkers) break;
                const task = globalQueue.shift();
                await processTask(task);
                if (isTornDown) break;
                const nextMax = Math.max(1, Math.min(4, parseInt(settings.concurrency, 10) || 2));
                if (activeWorkers > nextMax) break;
                if (globalQueue.length > 0) {
                    await new Promise(r => setTimeout(r, 60));
                }
            }
            activeWorkers--;
            if (isTornDown) return;

            Object.keys(hostRegistry).forEach(h => {
                const hData = hostRegistry[h];
                if (hData.isRunning) {
                    const hasPending = hData.items.some(i => !i.finalUrl && (i.isResolving || globalQueue.includes(i)));
                    if (!hasPending) {
                        hData.isRunning = false;
                        if (settings.autoCopy && hData.completed > 0) {
                            const urls = getSelectedScopeUrls();
                            if (urls.length > 0) {
                                copyTextToClipboard(urls.join('\n'));
                                showToast('Auto-Copied Links', `Copied ${urls.length} decrypted link(s) to clipboard.`, 'success', 5000);
                            }
                        }
                    }
                }
            });

            updateToolbarState();
            updateModeBadgeAndControls();
            checkAutoRetryPass();
        }

        function enqueueTasks(taskList) {
            if (isTornDown) return;
            const needsBgWorker = taskList.some(t => !(settings.instantCnl && t.cnlUrl && !t.forceManualOnce));
            if (needsBgWorker && !isExtensionContextValid()) {
                showToast(
                    'Extension Updated / Reloaded',
                    'Please refresh this page (F5) to reconnect the decryptor.',
                    'warn',
                    6000
                );
                return;
            }

            const maxWorkers = Math.max(1, Math.min(4, parseInt(settings.concurrency, 10) || 2));
            taskList.forEach(task => {
                if (!task.finalUrl && !task.isResolving && !globalQueue.includes(task)) {
                    globalQueue.push(task);
                }
            });

            const targetTotalWorkers = Math.min(maxWorkers, globalQueue.length + activeWorkers);
            const workersToSpawn = targetTotalWorkers - activeWorkers;
            for (let i = 0; i < workersToSpawn; i++) {
                queueWorker();
            }
        }

        function getScopeTasks(selectedVal) {
            if (selectedVal === '__all__') {
                return allRowTasks;
            }
            const hostKey = resolveBaseHostKey(selectedVal);
            return hostRegistry[hostKey] ? hostRegistry[hostKey].items : [];
        }

        function runScopeQueue(selectedVal) {
            if (isTornDown) return;
            const scopeTasks = getScopeTasks(selectedVal);
            let pendingItems = scopeTasks.filter(i => !i.finalUrl);
            if (settings.skipOffline) {
                const onlineOnly = pendingItems.filter(i => i.isOnline);
                if (onlineOnly.length > 0) {
                    pendingItems = onlineOnly;
                }
            }
            if (pendingItems.length === 0) return;

            if (selectedVal === '__all__') {
                Object.keys(hostRegistry).forEach(h => {
                    if (hostRegistry[h].completed < hostRegistry[h].total) {
                        hostRegistry[h].isRunning = true;
                    }
                });
            } else {
                const hostKey = resolveBaseHostKey(selectedVal);
                if (hostRegistry[hostKey]) hostRegistry[hostKey].isRunning = true;
            }

            enqueueTasks(pendingItems);
            updateToolbarState();
        }

        let isAutoRetrying = false;
        let autoRetryTimerId = null;

        function checkAutoRetryPass() {
            if (isTornDown) return;
            const isAnyRunning = Object.values(hostRegistry).some(h => h.isRunning) || allRowTasks.some(t => t.isResolving) || activeWorkers > 0;
            if (isAnyRunning || isAutoRetrying) return;

            const eligibleTasks = allRowTasks.filter(t => t.isFailed && !t.finalUrl && !t.isResolving && t.autoRetriesLeft > 0);
            if (eligibleTasks.length > 0) {
                isAutoRetrying = true;
                eligibleTasks.forEach(t => { t.autoRetriesLeft--; });

                modeBadge.textContent = `↻ Retrying (${eligibleTasks.length})...`;
                modeBadge.title = `Auto-retrying ${eligibleTasks.length} failed link(s)...`;
                modeBadge.style.background = '#854d0e';
                modeBadge.style.borderColor = '#eab308';
                modeBadge.style.color = '#fef08a';

                autoRetryTimerId = setTimeout(() => {
                    autoRetryTimerId = null;
                    if (isTornDown) return;
                    isAutoRetrying = false;
                    updateModeBadgeAndControls();
                    enqueueTasks(eligibleTasks);
                }, 1200);
            } else {
                checkFailedTasks();
            }
        }

        function getSelectedScopeUrls() {
            const selectedValue = hostSelect.value;
            if (selectedValue === '__all__') {
                return allRowTasks.map(i => i.finalUrl).filter(Boolean);
            }
            if (selectedValue === 'pixeldrain-cdn') {
                const pdKey = hostList.find(h => h.includes('pixeldrain'));
                return pdKey
                    ? hostRegistry[pdKey].items
                        .map(i => i.finalUrl)
                        .filter(Boolean)
                        .map(url => url.replace('https://pixeldrain.com/u/', 'https://cdn.pixeldrain.eu.cc/'))
                    : [];
            }
            const hData = hostRegistry[selectedValue];
            return hData ? hData.items.map(i => i.finalUrl).filter(Boolean) : [];
        }

        let isHoldingRedecrypt = false;
        let copyFeedbackLockUntil = 0;

        function setHoldBarScale(ratio) {
            const clamped = Math.max(0, Math.min(1, ratio));
            decryptHoldFill.style.setProperty('transform', `scaleX(${clamped})`, 'important');
        }

        function updateToolbarState() {
            if (isTornDown) return;
            const totalDoneAll = allRowTasks.filter(t => Boolean(t.finalUrl)).length;
            const optAll = document.getElementById('opt-host-__all__');
            if (optAll) {
                optAll.textContent = `All Hosts (${totalDoneAll}/${allRowTasks.length})`;
            }

            const pdKey = Object.keys(hostRegistry).find(h => h.includes('pixeldrain'));
            const pd = pdKey ? hostRegistry[pdKey] : null;

            hostList.forEach(host => {
                const hInfo = hostRegistry[host];
                const opt = document.getElementById(`opt-host-${host.replace(/[^a-zA-Z0-9]/g, '_')}`);
                if (opt) opt.textContent = `${cleanHostName(host)} (${hInfo.completed}/${hInfo.total})`;
            });

            if (pd) {
                const optCdn = document.getElementById('opt-host-pixeldrain_cdn');
                if (optCdn) optCdn.textContent = `CDN Pixeldrain (${pd.completed}/${pd.total})`;
            }

            const selectedVal = hostSelect.value;
            const isAll = selectedVal === '__all__';
            let completed = 0;
            let total = 0;
            let isRunning = false;

            if (isAll) {
                completed = totalDoneAll;
                total = allRowTasks.length;
                isRunning = Object.values(hostRegistry).some(h => h.isRunning) || activeWorkers > 0;
            } else {
                const baseHost = resolveBaseHostKey(selectedVal);
                const hData = hostRegistry[baseHost];
                if (hData) {
                    completed = hData.completed;
                    total = hData.total;
                    isRunning = hData.isRunning || hData.items.some(i => i.isResolving);
                }
            }

            if (!isHoldingRedecrypt) {
                setHoldBarScale(0);
                decryptBtn.classList.remove('is-holding');
                if (completed === total && total > 0) {
                    decryptBtn.disabled = false;
                    decryptBtn.className = 'fc-btn-base state-completed';
                    decryptBtn.dataset.state = 'completed';
                    decryptLabel.textContent = '✓ Decrypted';
                    decryptBtn.title = 'Click & hold for 2 seconds to force re-decrypt';
                } else if (isRunning) {
                    decryptBtn.disabled = true;
                    decryptBtn.className = 'fc-btn-base state-running';
                    decryptBtn.dataset.state = 'running';
                    decryptLabel.textContent = `Decrypting (${completed}/${total})`;
                    decryptBtn.title = '';
                } else {
                    decryptBtn.disabled = false;
                    decryptBtn.className = 'fc-btn-base state-ready';
                    decryptBtn.dataset.state = 'ready';
                    decryptLabel.textContent = isAll ? '⚡ Decrypt All' : '⚡ Decrypt';
                    decryptBtn.title = '';
                }
            }

            if (Date.now() >= copyFeedbackLockUntil) {
                if (completed > 0) {
                    copyBtn.disabled = false;
                    copyBtn.className = 'fc-btn-base fc-enabled';
                    copyBtn.textContent = `📋 Copy Links (${completed}/${total})`;
                } else {
                    copyBtn.disabled = true;
                    copyBtn.className = 'fc-btn-base fc-disabled';
                    copyBtn.textContent = 'Copy Links';
                }
            }

            checkFailedTasks();
        }

        function checkFailedTasks() {
            if (isTornDown) return;
            const failedTasks = allRowTasks.filter(t => t.isFailed && !t.finalUrl && !t.isResolving);
            if (failedTasks.length > 0) {
                retryAllBtn.style.setProperty('display', 'inline-flex', 'important');
                retryAllBtn.textContent = `↻ Retry Failed (${failedTasks.length})`;
                retryAllBtn.disabled = false;
            } else {
                retryAllBtn.style.setProperty('display', 'none', 'important');
            }
        }

        hostSelect.addEventListener('change', () => {
            if (isTornDown) return;
            copyFeedbackLockUntil = 0;
            updateToolbarState();
            if (settings.autoDecryptOnSelect && hostSelect.value !== '__all__') {
                const baseHost = resolveBaseHostKey(hostSelect.value);
                const hData = hostRegistry[baseHost];
                if (hData && hData.completed < hData.total && !hData.isRunning) {
                    runScopeQueue(hostSelect.value);
                }
            }
        });

        // ====================================================================
        // CLICK & HOLD (1.8s) FORCE RE-DECRYPT
        // ====================================================================
        const HOLD_DURATION_MS = 1800;
        let holdStartTime = 0;
        let holdAnimFrame = null;
        let holdTriggered = false;

        function cancelHoldRedecrypt(wasShortClick = false) {
            if (holdAnimFrame) {
                cancelAnimationFrame(holdAnimFrame);
                holdAnimFrame = null;
            }
            if (isHoldingRedecrypt) {
                isHoldingRedecrypt = false;
                decryptBtn.classList.remove('is-holding');
                setHoldBarScale(0);
                updateToolbarState();
                if (!isTornDown && wasShortClick && !holdTriggered) {
                    showToast(
                        'Hold to Force Re-Decrypt',
                        'Click and hold the "✓ Decrypted" button for 2 seconds to re-decrypt fresh links.',
                        'warn',
                        5000
                    );
                }
            }
        }

        function tickHoldProgress() {
            if (isTornDown || !isHoldingRedecrypt) {
                holdAnimFrame = null;
                return;
            }
            const elapsed = performance.now() - holdStartTime;
            const ratio = Math.min(1, elapsed / HOLD_DURATION_MS);
            setHoldBarScale(ratio);

            if (ratio >= 1) {
                holdTriggered = true;
                isHoldingRedecrypt = false;
                decryptBtn.classList.remove('is-holding');
                setHoldBarScale(0);

                const scopeTasks = getScopeTasks(hostSelect.value);
                removeResolvedCacheEntries(scopeTasks.map(t => t.rawHref));
                scopeTasks.forEach(task => resetTaskToPending(task, true));
                updateToolbarState();
                showToast(
                    'Force Re-Decrypt Started',
                    `Re-decrypting ${scopeTasks.length} link(s) manually...`,
                    'success',
                    5000
                );
                runScopeQueue(hostSelect.value);
                return;
            }
            holdAnimFrame = requestAnimationFrame(tickHoldProgress);
        }

        decryptBtn.addEventListener('pointerdown', (e) => {
            if (isTornDown || e.button !== 0) return;
            if (decryptBtn.dataset.state === 'completed') {
                isHoldingRedecrypt = true;
                holdTriggered = false;
                holdStartTime = performance.now();
                decryptBtn.classList.add('is-holding');
                decryptLabel.textContent = 'Hold to Re-Decrypt...';
                setHoldBarScale(0.02);
                holdAnimFrame = requestAnimationFrame(tickHoldProgress);
            }
        });

        decryptBtn.addEventListener('pointerup', () => {
            if (isHoldingRedecrypt) {
                const elapsed = performance.now() - holdStartTime;
                cancelHoldRedecrypt(elapsed < HOLD_DURATION_MS);
            }
        });

        decryptBtn.addEventListener('pointerleave', () => {
            if (isHoldingRedecrypt) {
                cancelHoldRedecrypt(false);
            }
        });

        decryptBtn.addEventListener('pointercancel', () => {
            if (isHoldingRedecrypt) {
                cancelHoldRedecrypt(false);
            }
        });

        decryptBtn.addEventListener('click', (e) => {
            if (isTornDown) return;
            if (decryptBtn.dataset.state === 'ready') {
                runScopeQueue(hostSelect.value);
            } else if (decryptBtn.dataset.state === 'completed') {
                e.preventDefault();
            }
        });

        copyBtn.addEventListener('click', () => {
            if (isTornDown) return;
            const urls = getSelectedScopeUrls();
            if (!urls.length) return;
            copyTextToClipboard(urls.join('\n'));
            copyFeedbackLockUntil = Date.now() + 1600;
            copyBtn.textContent = `✓ Copied (${urls.length})!`;
            showToast(
                'Copied to Clipboard',
                `Copied ${urls.length} decrypted link(s) to your clipboard.`,
                'success',
                5000
            );
            setTimeout(() => {
                if (isTornDown) return;
                copyFeedbackLockUntil = 0;
                updateToolbarState();
            }, 1600);
        });

        retryAllBtn.addEventListener('click', () => {
            if (isTornDown) return;
            const failedTasks = allRowTasks.filter(t => t.isFailed && !t.finalUrl && !t.isResolving);
            if (failedTasks.length === 0) return;
            retryAllBtn.disabled = true;
            retryAllBtn.textContent = 'Retrying...';
            failedTasks.forEach(t => {
                t.isFailed = false;
                t.autoRetriesLeft = MAX_AUTO_RETRY_PASSES;
            });
            enqueueTasks(failedTasks);
        });

        // --------------------------------------------------------------------
        // 9. NATIVE AES-128-CBC CNL + MANUAL HYBRID MATCHER
        // --------------------------------------------------------------------
        function hexToUint8Array(hexString) {
            const clean = hexString.replace(/[^0-9a-fA-F]/g, '');
            const bytes = new Uint8Array(clean.length / 2);
            for (let i = 0; i < clean.length; i += 2) {
                bytes[i / 2] = parseInt(clean.substring(i, i + 2), 16);
            }
            return bytes;
        }

        function base64ToUint8Array(base64) {
            const binaryString = window.atob(base64.replace(/\s+/g, ''));
            const bytes = new Uint8Array(binaryString.length);
            for (let i = 0; i < binaryString.length; i++) {
                bytes[i] = binaryString.charCodeAt(i);
            }
            return bytes;
        }

        async function decryptCNLPayload(keyHex, cryptedB64) {
            try {
                const keyBytes = hexToUint8Array(keyHex);
                const cipherBytes = base64ToUint8Array(cryptedB64);
                const cryptoKey = await window.crypto.subtle.importKey(
                    'raw', keyBytes, { name: 'AES-CBC' }, false, ['decrypt']
                );
                const decryptedBuffer = await window.crypto.subtle.decrypt(
                    { name: 'AES-CBC', iv: keyBytes }, cryptoKey, cipherBytes
                );
                const text = new TextDecoder().decode(decryptedBuffer);
                return text
                    .split(/[\r\n]+/)
                    .map(s => s.replace(/[\x00-\x1F]+/g, '').trim())
                    .filter(s => /^https?:\/\//i.test(s));
            } catch (err) {
                return [];
            }
        }

        async function extractAndBindCNLPayloads() {
            const payloads = [];
            const seenSig = new Set();
            const addPayload = (k, c) => {
                if (!k || !c) return;
                const cleanK = k.trim();
                const cleanC = c.trim();
                if (!/^[0-9a-fA-F]{32}$/.test(cleanK) || !cleanC) return;
                const sig = cleanK.toLowerCase() + ':' + cleanC;
                if (seenSig.has(sig)) return;
                seenSig.add(sig);
                payloads.push({ keyHex: cleanK, cryptedB64: cleanC });
            };

            const cnlRegex = /CNLPOP\s*\(\s*['"][^'"]*['"]\s*,\s*['"]([0-9a-fA-F]{32})['"]\s*,\s*['"]([^'"]+)['"]/gi;
            const html = document.documentElement.innerHTML || '';
            let m;
            while ((m = cnlRegex.exec(html)) !== null) {
                addPayload(m[1], m[2]);
            }

            document.querySelectorAll('form').forEach(form => {
                const cEl = form.querySelector('input[name="crypted" i]');
                const jkEl = form.querySelector('input[name="jk" i]');
                if (cEl && jkEl && cEl.value && jkEl.value) {
                    const km = jkEl.value.match(/([0-9a-fA-F]{32})/);
                    if (km) addPayload(km[1], cEl.value);
                }
            });

            const cInputs = Array.from(document.querySelectorAll('input[name="crypted" i]'));
            const jkInputs = Array.from(document.querySelectorAll('input[name="jk" i]'));
            for (let i = 0; i < Math.min(cInputs.length, jkInputs.length); i++) {
                const km = (jkInputs[i].value || '').match(/([0-9a-fA-F]{32})/);
                if (km && cInputs[i].value) addPayload(km[1], cInputs[i].value);
            }

            if (payloads.length === 0) return 0;

            const perPayloadUrls = [];
            const allUrls = [];
            const seenBatch = new Set();

            for (const p of payloads) {
                if (isTornDown) return 0;
                const urls = await decryptCNLPayload(p.keyHex, p.cryptedB64);
                if (isTornDown) return 0;
                if (urls.length === 0) continue;
                const batchSig = urls.join('\n');
                if (seenBatch.has(batchSig)) continue;
                seenBatch.add(batchSig);
                perPayloadUrls.push(urls);
                allUrls.push(...urls);
            }

            if (allUrls.length === 0) return 0;

            const cnlByTableHost = {};
            const unmatchedBatches = [];

            const matchTableHost = (urlStr) => {
                let dom = '';
                try { dom = normalizeHostDomain(new URL(urlStr).hostname); } catch { return ''; }
                const domRoot = dom.split('.')[0];

                for (const th of hostList) {
                    if (normalizeHostDomain(th) === dom) return th;
                }
                for (const th of hostList) {
                    const thRoot = normalizeHostDomain(th).split('.')[0];
                    if (thRoot && thRoot !== 'other' && (thRoot === domRoot || dom.includes(thRoot))) {
                        return th;
                    }
                }
                return '';
            };

            for (const batch of perPayloadUrls) {
                const batchUnmatched = [];
                for (const u of batch) {
                    const th = matchTableHost(u);
                    if (th) {
                        if (!cnlByTableHost[th]) cnlByTableHost[th] = [];
                        cnlByTableHost[th].push(u);
                    } else {
                        batchUnmatched.push(u);
                    }
                }
                if (batchUnmatched.length > 0) unmatchedBatches.push(batchUnmatched);
            }

            let boundCount = 0;
            const matchedHosts = new Set();

            for (const th of hostList) {
                const hItems = hostRegistry[th].items;
                const cUrls = cnlByTableHost[th] || [];
                if (hItems.length > 0 && cUrls.length === hItems.length) {
                    hItems.forEach((task, idx) => {
                        task.cnlUrl = cUrls[idx];
                        boundCount++;
                    });
                    matchedHosts.add(th);
                }
            }

            if (hostList.length === 1 && !matchedHosts.has(hostList[0])) {
                const th = hostList[0];
                const hItems = hostRegistry[th].items;
                if (allUrls.length === hItems.length) {
                    hItems.forEach((task, idx) => {
                        task.cnlUrl = allUrls[idx];
                        boundCount++;
                    });
                    matchedHosts.add(th);
                }
            }

            if (unmatchedBatches.length > 0) {
                const remHosts = hostList.filter(th => !matchedHosts.has(th) && !(cnlByTableHost[th] && cnlByTableHost[th].length));
                if (unmatchedBatches.length === remHosts.length) {
                    const allMatch = remHosts.every((th, i) => hostRegistry[th].items.length === unmatchedBatches[i].length);
                    if (allMatch) {
                        remHosts.forEach((th, i) => {
                            hostRegistry[th].items.forEach((task, rIdx) => {
                                task.cnlUrl = unmatchedBatches[i][rIdx];
                                boundCount++;
                            });
                            matchedHosts.add(th);
                        });
                    }
                }
            }

            return boundCount;
        }

        function updateModeBadgeAndControls() {
            if (isTornDown) return;
            const totalTasks = allRowTasks.length;
            const cnlBoundTasks = allRowTasks.filter(t => Boolean(t.cnlUrl)).length;

            if (settings.instantCnl && cnlBoundTasks > 0) {
                if (cnlBoundTasks === totalTasks) {
                    modeBadge.textContent = '⚡ Instant CNL';
                    modeBadge.title = "Mode: Instant AES-128 Click'n'Load Decryption";
                    modeBadge.style.background = '#064e3b';
                    modeBadge.style.color = '#34d399';
                    modeBadge.style.borderColor = '#10b981';
                } else {
                    modeBadge.textContent = `⚡ Hybrid (${settings.concurrency}x)`;
                    modeBadge.title = `Mode: Hybrid CNL + Invisible (${settings.concurrency}x Parallel)`;
                    modeBadge.style.background = '#064e3b';
                    modeBadge.style.color = '#34d399';
                    modeBadge.style.borderColor = '#10b981';
                }
            } else {
                modeBadge.textContent = `👻 Invisible (${settings.concurrency}x)`;
                modeBadge.title = `Mode: Invisible (${settings.concurrency}x Parallel Resolution)`;
                modeBadge.style.background = '#1e1b4b';
                modeBadge.style.color = '#a5b4fc';
                modeBadge.style.borderColor = '#4f46e5';
            }
            updateToolbarState();
        }

        function handleCnlToggleChange() {
            if (isTornDown) return;
            const hasAnyCnl = allRowTasks.some(t => Boolean(t.cnlUrl));
            if (!hasAnyCnl) {
                updateModeBadgeAndControls();
                return;
            }

            if (settings.instantCnl) {
                allRowTasks.forEach(task => {
                    if (task.cnlUrl && !task.finalUrl) {
                        applySuccessToTask(task, task.cnlUrl, false);
                    }
                });
            } else {
                allRowTasks.forEach(task => {
                    if (task.cnlUrl && task.finalUrl === (task.host.includes('pixeldrain') ? task.cnlUrl.split('#')[0] : task.cnlUrl)) {
                        resetTaskToPending(task, false);
                    }
                });
            }
            updateModeBadgeAndControls();
        }

        async function startDecryptionSuite() {
            if (isTornDown) return;
            modeBadge.textContent = 'Checking CNL...';

            try {
                const boundCount = await extractAndBindCNLPayloads();
                if (isTornDown) return;
                if (boundCount > 0 && settings.instantCnl) {
                    allRowTasks.forEach(task => {
                        if (task.cnlUrl) {
                            applySuccessToTask(task, task.cnlUrl, false);
                        }
                    });
                }
            } catch (e) { }

            if (isTornDown) return;

            // Restore previously resolved manual links from per-tab sessionStorage (e.g., after OFF -> ON)
            const cachedUrls = loadResolvedCache();
            allRowTasks.forEach(task => {
                if (!task.finalUrl && cachedUrls[task.rawHref]) {
                    applySuccessToTask(task, cachedUrls[task.rawHref], false);
                }
            });

            updateModeBadgeAndControls();
        }

        function copyTextToClipboard(text) {
            if (navigator.clipboard && window.isSecureContext) {
                navigator.clipboard.writeText(text).catch(() => fallbackCopy(text));
            } else {
                fallbackCopy(text);
            }
        }

        function fallbackCopy(text) {
            const temp = document.createElement('textarea');
            temp.value = text;
            temp.style.position = 'fixed';
            temp.style.opacity = '0';
            document.body.appendChild(temp);
            temp.select();
            try { document.execCommand('copy'); } catch (e) { }
            document.body.removeChild(temp);
        }

        // Register in-memory state cleanup (DOM restoration is handled centrally by page-shield.js)
        teardownCallbacks.push(() => {
            globalQueue.length = 0;
            isHoldingRedecrypt = false;
            isHoldingRestore = false;
            if (holdAnimFrame) {
                cancelAnimationFrame(holdAnimFrame);
                holdAnimFrame = null;
            }
            if (restoreHoldAnim) {
                cancelAnimationFrame(restoreHoldAnim);
                restoreHoldAnim = null;
            }
            if (autoRetryTimerId !== null) {
                clearTimeout(autoRetryTimerId);
                autoRetryTimerId = null;
            }
            closeSettingsPopover();
            onSettingsExternalSync = null;
        });

        startDecryptionSuite();
    }

    function checkTabPowerAllowed() {
        return new Promise((resolve) => {
            if (isTornDown || !isExtensionContextValid()) {
                resolve(false);
                return;
            }
            try {
                chrome.runtime.sendMessage(
                    { type: 'CHECK_TAB_POWER', url: window.location.href },
                    (res) => {
                        try {
                            if (chrome.runtime && chrome.runtime.lastError) {
                                resolve(true);
                                return;
                            }
                            resolve(!res || res.enabled !== false);
                        } catch {
                            resolve(true);
                        }
                    }
                );
            } catch {
                resolve(true);
            }
        });
    }

    async function mountWhenReady() {
        if (isTornDown || !isExtensionContextValid()) return;
        const allowed = await checkTabPowerAllowed();
        if (isTornDown || !isExtensionContextValid()) return;
        if (!allowed) {
            teardownDecryptor();
            return;
        }
        await loadSettings();
        if (isTornDown || !isExtensionContextValid()) return;
        if (document.documentElement) {
            document.documentElement.dataset.fcMounted = 'true';
        }
        setShieldActive(Boolean(settings.blockAds));
        const staleStyle = document.getElementById('fc-decryptor-styles');
        if (staleStyle) staleStyle.remove();
        const styleTarget = document.head || document.documentElement;
        if (styleTarget) {
            styleTarget.appendChild(style);
        }
        initTracker();
    }

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', mountWhenReady, { once: true, signal: abortController.signal });
    } else {
        mountWhenReady();
    }
})();