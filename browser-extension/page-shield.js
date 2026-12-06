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

(() => {
    'use strict';

    const lowerPath = window.location.pathname.toLowerCase();
    if (
        window.location.search.includes('__cf_chl_') ||
        lowerPath.startsWith('/cdn-cgi/') ||
        lowerPath.startsWith('/helper.html') ||
        lowerPath.startsWith('/dlc/')
    ) {
        return;
    }

    const IS_FIREFOX = typeof navigator !== 'undefined' && /Firefox\//i.test(navigator.userAgent || '');

    // If a previous instance exists (e.g., OFF -> ON or live extension reload),
    // cleanly tear down its observers/timers/listeners before upgrading in place.
    if (window.__FC_PAGE_SHIELD__) {
        try {
            if (typeof window.__FC_PAGE_SHIELD__.destroyInstance === 'function') {
                window.__FC_PAGE_SHIELD__.destroyInstance();
            } else if (typeof window.__FC_PAGE_SHIELD__.enable === 'function') {
                window.__FC_PAGE_SHIELD__.enable();
                return;
            }
        } catch (e) { }
    }

    // Preserve true native browser APIs once so hot re-injections never double-wrap them
    if (!window.__FC_NATIVE_APIS__) {
        const nativeApis = {
            open: window.open,
            anchorClick:
                typeof HTMLAnchorElement !== 'undefined' && HTMLAnchorElement.prototype
                    ? HTMLAnchorElement.prototype.click
                    : null,
            play:
                typeof HTMLMediaElement !== 'undefined' && HTMLMediaElement.prototype
                    ? HTMLMediaElement.prototype.play
                    : null,
            Audio: typeof window.Audio === 'function' ? window.Audio : null,
            audioCtxResume:
                typeof window.AudioContext === 'function' && window.AudioContext.prototype
                    ? window.AudioContext.prototype.resume
                    : null,
            webkitAudioCtxResume:
                typeof window.webkitAudioContext === 'function' && window.webkitAudioContext.prototype
                    ? window.webkitAudioContext.prototype.resume
                    : null,
            audioNodeConnect:
                typeof window.AudioNode === 'function' && window.AudioNode.prototype
                    ? window.AudioNode.prototype.connect
                    : null
        };
        try {
            Object.defineProperty(window, '__FC_NATIVE_APIS__', {
                value: nativeApis,
                writable: false,
                enumerable: false,
                configurable: false
            });
        } catch (e) {
            window.__FC_NATIVE_APIS__ = nativeApis;
        }
    }

    const {
        open: origOpen,
        anchorClick: origAnchorClick,
        play: origPlay,
        Audio: OrigAudio,
        audioCtxResume: origAudioCtxResume,
        webkitAudioCtxResume: origWebkitAudioCtxResume,
        audioNodeConnect: origAudioNodeConnect
    } = window.__FC_NATIVE_APIS__;

    const SHIELD_STYLE_ID = 'fc-shield-style';
    const SHIELD_HIDDEN_ATTR = 'data-fc-shield-hidden';
    const AD_SELECTOR = [
        '#dk-layer',
        '#ddownload-rect',
        '#ddownload-banner',
        'span.hz-wrap',
        '[id*="-rect"]',
        '[id*="-banner"]',
        '[class*="sponsor"]',
        '.window.container > div[style*="margin-bottom:50px"]',
        '.window.container > div[style*="margin-bottom: 50px"]',
        'iframe[src*="werbemanager"]',
        'iframe[src*="popads"]',
        'iframe[src*="adsterra"]',
        'iframe[src*="exoclick"]',
        'iframe[src*="bla3.php"]',
        'iframe[src*="muh2.php"]',
        'iframe[src*="this-is-not-tracking.php"]',
        'img[src*="oxo.php"]',
        'img[src*="bla3.php"]',
        'img[src*="muh2.php"]',
        'img[src*="something.php"]'
    ].join(', ');

    const instanceAbortController = new AbortController();
    const mutedAudioState = new WeakMap();

    function isOwnExtensionNode(node) {
        if (!node || node.nodeType !== 1) return false;
        const id = node.id || '';
        if (id.startsWith('fc-')) return true;
        if (
            node.classList &&
            (node.classList.contains('fc-injected') || node.classList.contains('fc-resolver-iframe'))
        ) {
            return true;
        }
        return false;
    }

    // Unified single source of truth for restoring Filecrypt's original DOM
    // (Used by normal teardown, live reload cleanup, and Firefox uninstall/disable watchdog)
    function restoreFilecryptDom() {
        try {
            document.querySelectorAll('iframe.fc-resolver-iframe').forEach((ifr) => {
                try {
                    ifr.src = 'about:blank';
                    ifr.remove();
                } catch (e) { }
            });

            [
                'fc-cf-blocked-banner',
                'fc-captcha-overlay',
                'fc-update-modal-overlay',
                'fc-float-toast',
                'fc-settings-popover',
                'fc-native-toolbar',
                'fc-decryptor-styles'
            ].forEach((id) => {
                const el = document.getElementById(id);
                if (el) el.remove();
            });

            document.querySelectorAll('.fc-injected').forEach((el) => el.remove());

            document.querySelectorAll('td[data-fc-orig-class], td.fc-action-cell').forEach((cell) => {
                const origClass = cell.getAttribute('data-fc-orig-class');
                cell.classList.remove('fc-action-cell');
                cell.removeAttribute('data-fc-orig-class');
                if (origClass === '__none__') {
                    if (!cell.className.trim()) cell.removeAttribute('class');
                } else if (origClass !== null) {
                    cell.setAttribute('class', origClass);
                }
            });

            document.querySelectorAll('.fc-orig-hidden').forEach((el) => {
                el.classList.remove('fc-orig-hidden');
            });

            document.querySelectorAll('tr.fc-episode-start, tr.fc-row-offline, tr.fc-row-pinned, tr.fc-hidden-row').forEach((row) => {
                row.classList.remove('fc-episode-start', 'fc-row-offline', 'fc-row-pinned', 'fc-hidden-row');
            });

            document.querySelectorAll('table[data-fc-initialized]').forEach((tbl) => {
                delete tbl.dataset.fcInitialized;
            });

            if (document.documentElement) {
                delete document.documentElement.dataset.fcShieldActive;
                delete document.documentElement.dataset.fcSkipOffline;
                delete document.documentElement.dataset.fcMounted;
                delete document.documentElement.dataset.fcPong;
            }
        } catch (e) { }
    }

    const shield = {
        active: true,
        observer: null,
        cleanRafId: null,
        watchdogTimerId: null,

        ensureStyle() {
            if (!this.active) return;
            if (document.getElementById(SHIELD_STYLE_ID)) return;
            const target = document.head || document.documentElement;
            if (!target) return;
            const s = document.createElement('style');
            s.id = SHIELD_STYLE_ID;
            s.textContent = `[${SHIELD_HIDDEN_ATTR}="1"] { display: none !important; }`;
            target.appendChild(s);
        },

        removeStyle() {
            const s = document.getElementById(SHIELD_STYLE_ID);
            if (s) s.remove();
        },

        hideEl(el) {
            if (!el || el.nodeType !== 1 || isOwnExtensionNode(el)) return;
            if (el.getAttribute(SHIELD_HIDDEN_ATTR) !== '1') {
                el.setAttribute(SHIELD_HIDDEN_ATTR, '1');
            }
        },

        muteAndHideMedia(mediaEl) {
            if (!mediaEl || isOwnExtensionNode(mediaEl)) return;
            if (!mutedAudioState.has(mediaEl)) {
                try {
                    mutedAudioState.set(mediaEl, { muted: mediaEl.muted, volume: mediaEl.volume });
                } catch (e) { }
            }
            try {
                mediaEl.muted = true;
                mediaEl.volume = 0;
                mediaEl.pause();
            } catch (e) { }
            this.hideEl(mediaEl);
        },

        cleanAds() {
            if (!this.active) return;
            this.ensureStyle();

            document.querySelectorAll('audio, video').forEach((m) => this.muteAndHideMedia(m));

            document.querySelectorAll(AD_SELECTOR).forEach((el) => this.hideEl(el));

            // Structural fake button blocker inside .butt1ns (blocks "High-speed Download" regardless of future name/URL,
            // while preserving Click'n Load, DLC, and the "block this!" anti-adblock honeypot)
            document.querySelectorAll('.butt1ns button, .butt1ns a').forEach((btn) => {
                if (isOwnExtensionNode(btn)) return;
                if ((btn.getAttribute('title') || '').toLowerCase() === 'block this!') return;
                const onclickStr = btn.getAttribute('onclick') || '';
                const isLegitCnlOrDlc =
                    Boolean(btn.closest('form.cnlform')) ||
                    btn.classList.contains('cnl') ||
                    btn.classList.contains('dlcdownload') ||
                    btn.id === 'cnl_btn' ||
                    onclickStr.includes('CNLPOP') ||
                    onclickStr.includes('DownloadDLC');
                if (!isLegitCnlOrDlc) {
                    const outerSpan = btn.closest('.butt1ns > span');
                    this.hideEl(outerSpan || btn);
                }
            });

            // Structural Shadow-DOM ad blocker (blocks #dk-layer, span.hz-wrap, #ddownload-banner, and any future renamed ad)
            const allEls = document.querySelectorAll('*');
            for (let i = 0; i < allEls.length; i++) {
                const el = allEls[i];
                if (!el.shadowRoot || isOwnExtensionNode(el)) continue;

                el.shadowRoot.querySelectorAll('audio, video').forEach((m) => this.muteAndHideMedia(m));

                const isAdShadow = Boolean(
                    el.id === 'dk-layer' ||
                    el.id === 'ddownload-banner' ||
                    (el.classList && el.classList.contains('hz-wrap')) ||
                    el.shadowRoot.querySelector(
                        '.rc-link, .rc-ad, .bn-link, .layer, .backdrop, .card, [role="dialog"], a[href*="/Link/"], a[rel*="sponsored"], a[target="_blank"]'
                    )
                );

                if (isAdShadow) {
                    this.hideEl(el);
                    // Also hide randomized 50px-margin ad wrapper div inside .window.container
                    const parent = el.parentElement;
                    if (
                        parent &&
                        parent.tagName === 'DIV' &&
                        parent.parentElement &&
                        parent.parentElement.classList &&
                        parent.parentElement.classList.contains('container') &&
                        !parent.classList.contains('butt1ns') &&
                        !isOwnExtensionNode(parent)
                    ) {
                        this.hideEl(parent);
                    }
                }
            }

            const isCaptchaPage = !!document.querySelector('form#cform, .protection');
            const hasRealTable = !!document.querySelector('table tbody tr td.status, table tbody tr td[title]');
            if (isCaptchaPage && !hasRealTable) {
                document.querySelectorAll('a[href*="/Link/"], a[target="_blank"]').forEach((a) => {
                    if (a.getAttribute(SHIELD_HIDDEN_ATTR) === '1' || isOwnExtensionNode(a)) return;
                    const href = (a.getAttribute('href') || '').toLowerCase();
                    if (!href.includes('cutcaptcha') && !href.includes('cloudflare')) {
                        this.hideEl(a);
                    }
                });
            }
        },

        scheduleClean() {
            if (!this.active || this.cleanRafId !== null) return;
            this.cleanRafId = window.requestAnimationFrame(() => {
                this.cleanRafId = null;
                if (this.active) {
                    this.cleanAds();
                }
            });
        },

        startObserver() {
            if (this.observer || !document.documentElement) return;
            this.observer = new MutationObserver((mutations) => {
                if (!this.active) return;
                // Ignore pure extension UI mutations (e.g., 100-row table mount) to prevent DOM scan storms
                let hasExternalAddition = false;
                for (let i = 0; i < mutations.length; i++) {
                    const added = mutations[i].addedNodes;
                    for (let j = 0; j < added.length; j++) {
                        const node = added[j];
                        if (node.nodeType === 1 && !isOwnExtensionNode(node)) {
                            hasExternalAddition = true;
                            break;
                        }
                    }
                    if (hasExternalAddition) break;
                }
                if (hasExternalAddition) {
                    this.scheduleClean();
                }
            });
            this.observer.observe(document.documentElement, { childList: true, subtree: true });
        },

        stopObserver() {
            if (this.cleanRafId !== null) {
                window.cancelAnimationFrame(this.cleanRafId);
                this.cleanRafId = null;
            }
            if (this.observer) {
                this.observer.disconnect();
                this.observer = null;
            }
        },

        // Firefox-only synchronous DOM ping-pong check:
        // Detects immediately if Firefox nuked the content.js sandbox on extension uninstall/disable.
        checkContentScriptAlive() {
            if (!IS_FIREFOX) return;
            try {
                const root = document.documentElement;
                if (!root || root.dataset.fcMounted !== 'true') return;
                root.dataset.fcPong = '0';
                document.dispatchEvent(new CustomEvent('fc-watchdog-ping'));
                if (root.dataset.fcPong === '1') {
                    delete root.dataset.fcPong;
                } else {
                    this.stopWatchdog();
                    this.disable();
                    restoreFilecryptDom();
                }
            } catch (e) { }
        },

        startWatchdog() {
            if (!IS_FIREFOX || this.watchdogTimerId !== null) return;
            this.watchdogTimerId = window.setInterval(() => {
                this.checkContentScriptAlive();
            }, 400);
        },

        stopWatchdog() {
            if (this.watchdogTimerId !== null) {
                window.clearInterval(this.watchdogTimerId);
                this.watchdogTimerId = null;
            }
        },

        restoreDom() {
            restoreFilecryptDom();
        },

        enable() {
            this.active = true;
            this.ensureStyle();
            if (document.documentElement && document.documentElement.dataset.fcMounted === 'true') {
                this.startWatchdog();
            }
            if (document.readyState !== 'loading') {
                this.cleanAds();
                this.startObserver();
            }
        },

        disable() {
            this.active = false;
            this.stopObserver();
            this.removeStyle();
            if (document.documentElement && document.documentElement.dataset.fcMounted === 'true') {
                this.startWatchdog();
            } else {
                this.stopWatchdog();
            }
            document.querySelectorAll(`[${SHIELD_HIDDEN_ATTR}="1"]`).forEach((el) => {
                el.removeAttribute(SHIELD_HIDDEN_ATTR);
                if ((el.tagName === 'AUDIO' || el.tagName === 'VIDEO') && mutedAudioState.has(el)) {
                    const prev = mutedAudioState.get(el);
                    try {
                        el.muted = prev.muted;
                        el.volume = prev.volume;
                    } catch (e) { }
                    mutedAudioState.delete(el);
                }
            });
        },

        destroyInstance() {
            this.stopWatchdog();
            this.stopObserver();
            instanceAbortController.abort();
        }
    };

    window.__FC_PAGE_SHIELD__ = shield;

    // Pass-through wrappers: always check current window.__FC_PAGE_SHIELD__.active
    if (!window.__FC_APIS_WRAPPED__) {
        try {
            Object.defineProperty(window, '__FC_APIS_WRAPPED__', {
                value: true,
                writable: false,
                enumerable: false,
                configurable: false
            });
        } catch (e) {
            window.__FC_APIS_WRAPPED__ = true;
        }

        window.open = function (url, target, features) {
            const currentShield = window.__FC_PAGE_SHIELD__;
            if (!currentShield || !currentShield.active || window.__FC_ALLOW_POPUPS__) {
                return origOpen.apply(window, arguments);
            }
            const urlStr = typeof url === 'string' ? url : String(url || '');
            const isDlcUrl =
                /^(?:https?:)?\/\/([a-z0-9-]+\.)*filecrypt\.[a-z]+\/DLC\/[^?#]+\.dlc(?:[?#].*)?$/i.test(urlStr) ||
                /^\/?DLC\/[^?#]+\.dlc(?:[?#].*)?$/i.test(urlStr);
            if (isDlcUrl) {
                try {
                    const a = document.createElement('a');
                    a.href = urlStr;
                    a.setAttribute('download', '');
                    a.style.display = 'none';
                    const hostNode = document.body || document.documentElement;
                    if (hostNode && origAnchorClick) {
                        hostNode.appendChild(a);
                        origAnchorClick.call(a);
                        a.remove();
                        return null;
                    }
                } catch (e) { }
                return origOpen.apply(window, arguments);
            }
            const isCnlHelper =
                target === 'CNL' ||
                /^(?:https?:)?\/\/([a-z0-9-]+\.)*filecrypt\.[a-z]+\/helper\.html(?:[?#].*)?$/i.test(urlStr) ||
                /^\/?helper\.html(?:[?#].*)?$/i.test(urlStr);
            if (isCnlHelper) {
                const win = origOpen.apply(window, arguments);
                if (win) return win;
                try {
                    document.dispatchEvent(new CustomEvent('fc-cnl-popup-blocked'));
                } catch (e) { }
                return {
                    postMessage() { },
                    focus() { },
                    close() { },
                    closed: true
                };
            }
            return null;
        };

        try {
            if (origAnchorClick) {
                HTMLAnchorElement.prototype.click = function () {
                    const currentShield = window.__FC_PAGE_SHIELD__;
                    if (!currentShield || !currentShield.active || isOwnExtensionNode(this)) {
                        return origAnchorClick.apply(this, arguments);
                    }
                    const href = (this.getAttribute('href') || this.href || '').toLowerCase();
                    const target = (this.getAttribute('target') || '').toLowerCase();
                    const isLegitDownload =
                        href.startsWith('blob:') ||
                        href.startsWith('data:') ||
                        /\/dlc\/[^?#]+\.dlc/i.test(href) ||
                        (this.hasAttribute('download') && !href.includes('/link/') && !href.includes('/duck/'));
                    if (isLegitDownload) {
                        return origAnchorClick.apply(this, arguments);
                    }
                    const isCaptchaOnly =
                        !!document.querySelector('form#cform, .protection') &&
                        !document.querySelector('table tbody tr td.status, table tbody tr td[title]');
                    if (
                        !this.isConnected ||
                        this.getAttribute(SHIELD_HIDDEN_ATTR) === '1' ||
                        target === '_blank' ||
                        href.includes('/link/') ||
                        href.includes('/duck/') ||
                        isCaptchaOnly
                    ) {
                        return;
                    }
                    return origAnchorClick.apply(this, arguments);
                };
            }

            if (origPlay) {
                HTMLMediaElement.prototype.play = function () {
                    const currentShield = window.__FC_PAGE_SHIELD__;
                    if (!currentShield || !currentShield.active) {
                        return origPlay.apply(this, arguments);
                    }
                    if (!mutedAudioState.has(this)) {
                        try {
                            mutedAudioState.set(this, { muted: this.muted, volume: this.volume });
                        } catch (e) { }
                    }
                    try {
                        this.muted = true;
                        this.volume = 0;
                        this.pause();
                    } catch (e) { }
                    return Promise.resolve();
                };
            }

            if (OrigAudio) {
                const WrappedAudio = function (...args) {
                    const a = new OrigAudio(...args);
                    const currentShield = window.__FC_PAGE_SHIELD__;
                    if (currentShield && currentShield.active) {
                        try {
                            mutedAudioState.set(a, { muted: a.muted, volume: a.volume });
                            a.muted = true;
                            a.volume = 0;
                        } catch (e) { }
                    }
                    return a;
                };
                WrappedAudio.prototype = OrigAudio.prototype;
                window.Audio = WrappedAudio;
            }

            if (origAudioCtxResume) {
                window.AudioContext.prototype.resume = function () {
                    const currentShield = window.__FC_PAGE_SHIELD__;
                    if (!currentShield || !currentShield.active) {
                        return origAudioCtxResume.apply(this, arguments);
                    }
                    try { this.suspend(); } catch (e) { }
                    return Promise.resolve();
                };
            }

            if (origWebkitAudioCtxResume) {
                window.webkitAudioContext.prototype.resume = function () {
                    const currentShield = window.__FC_PAGE_SHIELD__;
                    if (!currentShield || !currentShield.active) {
                        return origWebkitAudioCtxResume.apply(this, arguments);
                    }
                    try { this.suspend(); } catch (e) { }
                    return Promise.resolve();
                };
            }

            if (origAudioNodeConnect && typeof window.AudioDestinationNode === 'function') {
                window.AudioNode.prototype.connect = function (destination, ...rest) {
                    const currentShield = window.__FC_PAGE_SHIELD__;
                    if (
                        currentShield &&
                        currentShield.active &&
                        destination instanceof window.AudioDestinationNode
                    ) {
                        try {
                            if (this.context && typeof this.context.suspend === 'function') {
                                this.context.suspend();
                            }
                        } catch (e) { }
                        return destination;
                    }
                    return origAudioNodeConnect.call(this, destination, ...rest);
                };
            }
        } catch (e) { }
    }

    // Structural capture-phase bypass: window(capture) always executes before any
    // document(capture) click-hijack / ad-gate listener attached by Filecrypt.
    window.addEventListener('click', (e) => {
        if (!shield.active || !e.isTrusted || e.button !== 0) return;
        const target = e.target;
        if (!target || typeof target.closest !== 'function') return;

        const btn = target.closest('.butt1ns button.dlcdownload, .butt1ns button.cnl, .butt1ns #cnl_btn, form.cnlform button');
        if (!btn || btn.getAttribute(SHIELD_HIDDEN_ATTR) === '1') return;
        if ((btn.getAttribute('title') || '').toLowerCase() === 'block this!') return;

        e.stopPropagation();
        e.stopImmediatePropagation();
        e.preventDefault();

        if (typeof btn.onclick === 'function') {
            try { btn.onclick.call(btn, e); } catch (err) { }
            return;
        }

        const form = btn.closest('form.cnlform') || btn.form;
        if (form) {
            if (typeof form.onsubmit === 'function') {
                try { form.onsubmit.call(form, e); } catch (err) { }
            } else if (typeof form.requestSubmit === 'function') {
                try { form.requestSubmit(btn); } catch (err) { }
            }
        }
    }, { capture: true, signal: instanceAbortController.signal });

    // Listen for shield toggle & explicit DOM cleanup requests from content.js
    document.addEventListener('fc-shield-toggle', (e) => {
        let shouldEnable = Boolean(
            document.documentElement && document.documentElement.dataset.fcShieldActive === 'true'
        );
        try {
            if (e && typeof e.detail === 'boolean') {
                shouldEnable = e.detail;
            } else if (e && e.detail && typeof e.detail.active === 'boolean') {
                shouldEnable = e.detail.active;
            }
        } catch (err) { }
        if (!shouldEnable) {
            shield.disable();
        } else {
            shield.enable();
        }
    }, { signal: instanceAbortController.signal });

    document.addEventListener('fc-cleanup-dom', () => {
        shield.stopWatchdog();
        restoreFilecryptDom();
    }, { signal: instanceAbortController.signal });

    if (IS_FIREFOX) {
        window.addEventListener('focus', () => shield.checkContentScriptAlive(), {
            signal: instanceAbortController.signal
        });
        window.addEventListener('pageshow', () => shield.checkContentScriptAlive(), {
            signal: instanceAbortController.signal
        });
        document.addEventListener('visibilitychange', () => {
            if (!document.hidden) shield.checkContentScriptAlive();
        }, { signal: instanceAbortController.signal });
    }

    const onReady = () => {
        if (!shield.active) return;
        if (
            document.title === 'Just a moment...' &&
            !document.querySelector('#page, form#cform, .protection, .window.container')
        ) {
            return;
        }
        shield.cleanAds();
        shield.startObserver();
    };

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', onReady, {
            once: true,
            signal: instanceAbortController.signal
        });
    } else {
        onReady();
    }
})();