// ==============================================================================
// Filecrypt Decryptor (Browser Extension) v1.0.0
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

    const origOpen = window.open;
    window.open = function (url, target, features) {
        if (window.__FC_ALLOW_POPUPS__) {
            return origOpen.call(window, url, target, features);
        }
        return null;
    };

    // Block annoying audio/sound effects on Filecrypt containers
    const muteFilecryptAudio = () => {
        try {
            if (typeof HTMLMediaElement !== 'undefined' && HTMLMediaElement.prototype) {
                HTMLMediaElement.prototype.play = function () {
                    try {
                        this.muted = true;
                        this.volume = 0;
                        this.pause();
                    } catch (e) { }
                    return Promise.resolve();
                };
            }
            if (typeof window.Audio === 'function') {
                const OrigAudio = window.Audio;
                window.Audio = function () {
                    const a = new OrigAudio();
                    try {
                        a.muted = true;
                        a.volume = 0;
                    } catch (e) { }
                    return a;
                };
            }
            const muteCtx = (Ctx) => {
                if (typeof Ctx === 'function' && Ctx.prototype && Ctx.prototype.resume) {
                    Ctx.prototype.resume = function () {
                        try { this.suspend(); } catch (e) { }
                        return Promise.resolve();
                    };
                }
            };
            muteCtx(window.AudioContext);
            muteCtx(window.webkitAudioContext);
        } catch (e) { }
    };

    muteFilecryptAudio();

    const cleanAds = () => {
        document.querySelectorAll(
            'audio, #ddownload-rect, [id*="-rect"], [class*="sponsor"], iframe[src*="werbemanager"], iframe[src*="popads"], iframe[src*="adsterra"], iframe[src*="exoclick"]'
        ).forEach(el => el.remove());

        document.querySelectorAll('*').forEach(el => {
            if (el.shadowRoot) {
                if (el.shadowRoot.querySelector('.rc-link, .rc-ad, a[href*="/Link/"]')) {
                    el.remove();
                }
            }
        });

        const isCaptchaPage = !!document.querySelector('form#cform, .protection');
        const hasRealTable = !!document.querySelector('table tbody tr td.status, table tbody tr td[title]');
        if (isCaptchaPage && !hasRealTable) {
            document.querySelectorAll('a[href*="/Link/"], a[target="_blank"]').forEach(a => {
                const href = (a.getAttribute('href') || '').toLowerCase();
                if (!href.includes('cutcaptcha') && !href.includes('cloudflare')) {
                    a.remove();
                }
            });
        }
    };

    document.addEventListener('DOMContentLoaded', () => {
        cleanAds();
        if (document.documentElement) {
            const obs = new MutationObserver(cleanAds);
            obs.observe(document.documentElement, { childList: true, subtree: true });
        }

        const hasRealTable = !!document.querySelector('table tbody tr td.status, table tbody tr td[title]');
        if (hasRealTable) {
            try {
                const highestId = window.setTimeout(() => { }, 0);
                for (let i = 0; i <= highestId; i++) {
                    window.clearTimeout(i);
                    window.clearInterval(i);
                }
            } catch (e) { }
        }
    });
})();