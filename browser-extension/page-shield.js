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

    if (
        window.location.search.includes('__cf_chl_') ||
        window.location.pathname.startsWith('/cdn-cgi/')
    ) {
        return;
    }

    // Singleton guard: if already installed in MAIN world (e.g., OFF -> ON), just re-enable
    if (window.__FC_PAGE_SHIELD__) {
        window.__FC_PAGE_SHIELD__.enable();
        return;
    }

    const origOpen = window.open;
    const origPlay =
        typeof HTMLMediaElement !== 'undefined' && HTMLMediaElement.prototype
            ? HTMLMediaElement.prototype.play
            : null;
    const OrigAudio = typeof window.Audio === 'function' ? window.Audio : null;
    const origAudioCtxResume =
        typeof window.AudioContext === 'function' && window.AudioContext.prototype
            ? window.AudioContext.prototype.resume
            : null;
    const origWebkitAudioCtxResume =
        typeof window.webkitAudioContext === 'function' && window.webkitAudioContext.prototype
            ? window.webkitAudioContext.prototype.resume
            : null;

    const SHIELD_STYLE_ID = 'fc-shield-style';
    const SHIELD_HIDDEN_ATTR = 'data-fc-shield-hidden';
    const AD_SELECTOR =
        '#ddownload-rect, [id*="-rect"], [class*="sponsor"], iframe[src*="werbemanager"], iframe[src*="popads"], iframe[src*="adsterra"], iframe[src*="exoclick"]';

    const mutedAudioState = new WeakMap();

    function isOwnExtensionNode(node) {
        if (!node || node.nodeType !== 1) return false;
        const id = node.id || '';
        if (id.startsWith('fc-')) return true;
        if (node.classList && (node.classList.contains('fc-injected') || node.classList.contains('fc-resolver-iframe'))) {
            return true;
        }
        return false;
    }

    const shield = {
        active: true,
        observer: null,
        cleanRafId: null,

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

        cleanAds() {
            if (!this.active) return;
            this.ensureStyle();

            document.querySelectorAll('audio').forEach((a) => {
                if (!mutedAudioState.has(a)) {
                    try {
                        mutedAudioState.set(a, { muted: a.muted, volume: a.volume });
                    } catch (e) { }
                }
                try {
                    a.muted = true;
                    a.volume = 0;
                    a.pause();
                } catch (e) { }
                this.hideEl(a);
            });

            document.querySelectorAll(AD_SELECTOR).forEach((el) => this.hideEl(el));

            // Shadow-DOM ad containers (skip already-hidden & extension nodes)
            const allEls = document.querySelectorAll('*');
            for (let i = 0; i < allEls.length; i++) {
                const el = allEls[i];
                if (!el.shadowRoot) continue;
                if (el.getAttribute(SHIELD_HIDDEN_ATTR) === '1' || isOwnExtensionNode(el)) continue;
                if (el.shadowRoot.querySelector('.rc-link, .rc-ad, a[href*="/Link/"]')) {
                    this.hideEl(el);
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

        enable() {
            this.active = true;
            this.ensureStyle();
            if (document.readyState !== 'loading') {
                this.cleanAds();
                this.startObserver();
            }
        },

        disable() {
            this.active = false;
            this.stopObserver();
            this.removeStyle();
            document.querySelectorAll(`[${SHIELD_HIDDEN_ATTR}="1"]`).forEach((el) => {
                el.removeAttribute(SHIELD_HIDDEN_ATTR);
                if (el.tagName === 'AUDIO' && mutedAudioState.has(el)) {
                    const prev = mutedAudioState.get(el);
                    try {
                        el.muted = prev.muted;
                        el.volume = prev.volume;
                    } catch (e) { }
                    mutedAudioState.delete(el);
                }
            });
        }
    };

    window.__FC_PAGE_SHIELD__ = shield;

    // Pass-through wrappers: block popups & audio ONLY while shield.active === true
    window.open = function (url, target, features) {
        if (!shield.active || window.__FC_ALLOW_POPUPS__) {
            return origOpen.apply(window, arguments);
        }
        return null;
    };

    try {
        if (origPlay) {
            HTMLMediaElement.prototype.play = function () {
                if (!shield.active) {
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
                if (shield.active) {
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
                if (!shield.active) {
                    return origAudioCtxResume.apply(this, arguments);
                }
                try { this.suspend(); } catch (e) { }
                return Promise.resolve();
            };
        }

        if (origWebkitAudioCtxResume) {
            window.webkitAudioContext.prototype.resume = function () {
                if (!shield.active) {
                    return origWebkitAudioCtxResume.apply(this, arguments);
                }
                try { this.suspend(); } catch (e) { }
                return Promise.resolve();
            };
        }
    } catch (e) { }

    document.addEventListener('fc-shield-toggle', (e) => {
        if (e && e.detail && e.detail.active === false) {
            shield.disable();
        } else {
            shield.enable();
        }
    });

    const onReady = (isInitialLoad) => {
        if (!shield.active) return;
        shield.cleanAds();
        shield.startObserver();

        // Only sweep native Filecrypt ad timers ONCE during initial document load.
        // Never sweep during dynamic OFF -> ON re-injection (Blink shares timer IDs per LocalDOMWindow).
        if (isInitialLoad && !window.__FC_TIMERS_SWEPT__ && !document.getElementById('fc-decryptor-styles')) {
            const hasRealTable = !!document.querySelector('table tbody tr td.status, table tbody tr td[title]');
            if (hasRealTable) {
                window.__FC_TIMERS_SWEPT__ = true;
                try {
                    const highestId = window.setTimeout(() => { }, 0);
                    for (let i = 0; i <= highestId; i++) {
                        window.clearTimeout(i);
                        window.clearInterval(i);
                    }
                } catch (e) { }
            }
        }
    };

    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', () => onReady(true), { once: true });
    } else {
        onReady(false);
    }
})();