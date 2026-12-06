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

const RULE_ID_BASE_UNFRAME = 900;
const RULE_ID_MAIN_CSP_STRIP = 901;
const AD_RULE_BASE_ID = 910;
const JOB_RULE_BASE_ID = 2000;

const POWER_STORAGE_KEY = 'fc_power_state';
const SESSION_DISABLED_TABS_KEY = 'fc_disabled_tabs';
const UPDATE_CACHE_KEY = 'fc_ext_update_cache';
const UPDATE_CACHE_TTL_MS = 4 * 60 * 60 * 1000; // 4 hours
const CONTAINER_TTL_MS = 7 * 24 * 60 * 60 * 1000; // 7 days auto-prune
const MAX_DISABLED_CONTAINERS = 200;

const IS_FIREFOX = typeof navigator !== 'undefined' && /Firefox\//i.test(navigator.userAgent || '');

const MANIFEST_DATA = (() => {
  try {
    return (chrome.runtime && chrome.runtime.getManifest && chrome.runtime.getManifest()) || {};
  } catch {
    return {};
  }
})();

const LOCAL_EXT_VERSION = String(MANIFEST_DATA.version || '1.1.0').trim();

const FILECRYPT_URL_PATTERNS =
  Array.isArray(MANIFEST_DATA.host_permissions) && MANIFEST_DATA.host_permissions.length > 0
    ? MANIFEST_DATA.host_permissions
    : [
      '*://*.filecrypt.cc/*',
      '*://*.filecrypt.to/*',
      '*://*.filecrypt.co/*',
      '*://*.filecrypt.org/*',
      '*://*.filecrypt.is/*'
    ];

const FILECRYPT_DOMAINS = FILECRYPT_URL_PATTERNS.map((pattern) =>
  pattern.replace(/^\*:\/\/\*?\./, '').replace(/\/\*$/, '').toLowerCase()
).filter(Boolean);

const ACTIVE_ICON_PATHS = {
  16: 'icon/icon_16.png',
  32: 'icon/icon_32.png',
  48: 'icon/icon_48.png',
  64: 'icon/icon_64.png',
  128: 'icon/icon_128.png'
};

const AD_KEYWORDS = [
  'popads',
  'propeller',
  'adsterra',
  'exoclick',
  'doubleclick',
  'syndication',
  'ddownload.com/pricing',
  'werbemanager',
  '0pixel.php',
  'this-is-not-tracking.php',
  'bla3.php',
  'meh.php',
  'muh2.php',
  'oxo.php',
  'something.php',
  '/duck/'
];

const activeJobs = new Map();
const injectingTabs = new Map();
let ruleSlotCounter = 0;
let baseRulesPromise = null;
let powerStateLoadedPromise = null;
let powerOpChain = Promise.resolve();
let cachedGrayIcons = null;
let activeUpdateCheckPromise = null;
let activeChangelogPromise = null;

// Authoritative in-memory power state
let powerState = {
  globalEnabled: true,
  disabledContainers: {} // { "container:9cf7caae36": { ts: number, id: "9CF7CAAE36" } }
};
const disabledTabIds = new Set();

function nextJobRuleId() {
  const usedRuleIds = new Set();
  for (const job of activeJobs.values()) {
    if (job.ruleId) usedRuleIds.add(job.ruleId);
  }
  for (let i = 0; i < 60; i++) {
    ruleSlotCounter = (ruleSlotCounter + 1) % 60;
    const candidate = JOB_RULE_BASE_ID + ruleSlotCounter;
    if (!usedRuleIds.has(candidate)) {
      return candidate;
    }
  }
  ruleSlotCounter = (ruleSlotCounter + 1) % 60;
  return JOB_RULE_BASE_ID + ruleSlotCounter;
}

function parseFilecryptUrlInfo(url) {
  const info = {
    isFilecrypt: false,
    isCloudflare: false,
    isInjectable: false,
    isContainer: false,
    containerKey: null,
    containerId: null
  };
  if (!url || typeof url !== 'string') return info;
  try {
    const u = new URL(url);
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return info;
    const host = u.hostname.toLowerCase();
    const isFc = FILECRYPT_DOMAINS.some((d) => host === d || host.endsWith(`.${d}`));
    if (!isFc) return info;

    info.isFilecrypt = true;
    info.isCloudflare = u.search.includes('__cf_chl_') || u.pathname.startsWith('/cdn-cgi/');
    info.isInjectable = !u.pathname.startsWith('/cdn-cgi/');

    const cleanPath = u.pathname.replace(/\/+$/, '');
    const m = cleanPath.match(/^\/container\/([a-z0-9_-]+?)(?:\.html)?$/i);
    if (m && m[1]) {
      const rawId = m[1];
      info.isContainer = true;
      info.containerKey = `container:${rawId.toLowerCase()}`;
      info.containerId = rawId.toUpperCase();
    }
    return info;
  } catch {
    return info;
  }
}

function isInjectableFilecryptUrl(url) {
  return parseFilecryptUrlInfo(url).isInjectable;
}

function normalizePowerState(raw) {
  const now = Date.now();
  const globalEnabled =
    raw && typeof raw === 'object' && typeof raw.globalEnabled === 'boolean'
      ? raw.globalEnabled
      : true;

  const rawMap =
    raw && typeof raw === 'object' && raw.disabledContainers && typeof raw.disabledContainers === 'object'
      ? raw.disabledContainers
      : {};

  const entries = [];
  for (const [key, val] of Object.entries(rawMap)) {
    if (!key || !key.startsWith('container:')) continue;
    const ts = val && typeof val === 'object' && Number.isFinite(val.ts) ? val.ts : Number(val) || now;
    if (now - ts > CONTAINER_TTL_MS) continue;
    const fallbackId = key.slice('container:'.length).toUpperCase();
    const id = val && typeof val === 'object' && typeof val.id === 'string' ? val.id : fallbackId;
    entries.push([key, { ts, id }]);
  }

  entries.sort((a, b) => b[1].ts - a[1].ts);
  const pruned = Object.fromEntries(entries.slice(0, MAX_DISABLED_CONTAINERS));

  return {
    globalEnabled,
    disabledContainers: pruned
  };
}

async function ensurePowerStateLoaded() {
  if (powerStateLoadedPromise) return powerStateLoadedPromise;

  powerStateLoadedPromise = (async () => {
    try {
      const localRes = await chrome.storage.local.get([POWER_STORAGE_KEY]);
      powerState = normalizePowerState(localRes && localRes[POWER_STORAGE_KEY]);
    } catch {
      powerState = normalizePowerState(null);
    }

    try {
      if (chrome.storage && chrome.storage.session) {
        const sessRes = await chrome.storage.session.get([SESSION_DISABLED_TABS_KEY]);
        const arr = sessRes && Array.isArray(sessRes[SESSION_DISABLED_TABS_KEY])
          ? sessRes[SESSION_DISABLED_TABS_KEY]
          : [];
        disabledTabIds.clear();
        for (const id of arr) {
          if (Number.isInteger(id) && id >= 0) disabledTabIds.add(id);
        }
      }
    } catch { }
  })();

  return powerStateLoadedPromise;
}

function isSamePowerState(a, b) {
  if (!a || !b) return false;
  if (Boolean(a.globalEnabled) !== Boolean(b.globalEnabled)) return false;
  const aKeys = Object.keys(a.disabledContainers || {});
  const bKeys = Object.keys(b.disabledContainers || {});
  if (aKeys.length !== bKeys.length) return false;
  return aKeys.every((k) => Boolean(b.disabledContainers && b.disabledContainers[k]));
}

async function persistPowerState() {
  try {
    await chrome.storage.local.set({ [POWER_STORAGE_KEY]: powerState });
  } catch { }
}

async function persistDisabledTabsSession() {
  try {
    if (chrome.storage && chrome.storage.session) {
      await chrome.storage.session.set({
        [SESSION_DISABLED_TABS_KEY]: Array.from(disabledTabIds)
      });
    }
  } catch { }
}

function isTargetPaused(tabId, tabUrl) {
  const info = parseFilecryptUrlInfo(tabUrl);
  if (info.isContainer && info.containerKey) {
    return Boolean(powerState.disabledContainers[info.containerKey]);
  }
  if (Number.isInteger(tabId) && tabId >= 0 && disabledTabIds.has(tabId)) {
    return true;
  }
  return false;
}

function isEffectiveTabEnabled(tabId, tabUrl) {
  if (!powerState.globalEnabled) return false;
  return !isTargetPaused(tabId, tabUrl);
}

// ============================================================================
// CENTRALIZED UPDATE CHECKER & CHANGELOG FETCHER
// ============================================================================
function isNewerSemver(localVer, remoteVer) {
  const parse = (v) =>
    String(v || '')
      .replace(/^v/i, '')
      .split('-')[0]
      .split('.')
      .map((n) => parseInt(n, 10) || 0);
  const [l1 = 0, l2 = 0, l3 = 0] = parse(localVer);
  const [r1 = 0, r2 = 0, r3 = 0] = parse(remoteVer);
  if (r1 !== l1) return r1 > l1;
  if (r2 !== l2) return r2 > l2;
  return r3 > l3;
}

function sanitizeBrowserAssetName(name) {
  if (!name || typeof name !== 'string') return '';
  return IS_FIREFOX
    ? (/\.xpi$/i.test(name) ? name : '')
    : (/\.zip$/i.test(name) && !/firefox/i.test(name) ? name : '');
}

async function fetchAndCacheReleaseChangelog(remoteVer, forceNetwork = false) {
  if (!remoteVer) {
    return {
      ok: false,
      version: '',
      body: '',
      publishedAt: '',
      assetName: '',
      fetchError: 'Missing version'
    };
  }

  if (!forceNetwork) {
    try {
      const res = await chrome.storage.local.get([UPDATE_CACHE_KEY]);
      const info = res && res[UPDATE_CACHE_KEY];
      if (info && info.latestVersion === remoteVer && info.releaseNotes) {
        return {
          ok: true,
          version: remoteVer,
          body: info.releaseNotes,
          publishedAt: info.publishedAt || '',
          assetName: sanitizeBrowserAssetName(info.assetName),
          fetchError: null
        };
      }
    } catch { }
  }

  if (activeChangelogPromise) {
    return activeChangelogPromise;
  }

  activeChangelogPromise = (async () => {
    try {
      const apiUrl = `https://api.github.com/repos/ArvindSaini978/Filecrypt-Decryptor/releases/tags/ext-v${encodeURIComponent(remoteVer)}`;
      const res = await fetch(apiUrl, {
        headers: { Accept: 'application/vnd.github.v3+json' },
        cache: 'no-store'
      });
      if (!res.ok) {
        const reason =
          res.status === 403
            ? 'GitHub API rate limit reached (HTTP 403)'
            : `GitHub API returned HTTP ${res.status}`;
        return {
          ok: false,
          version: remoteVer,
          body: '',
          publishedAt: '',
          assetName: '',
          fetchError: reason
        };
      }

      const data = await res.json();
      const body = data && typeof data.body === 'string' ? data.body.trim() : '';
      const publishedAt = data && data.published_at ? String(data.published_at) : '';
      const assets = data && Array.isArray(data.assets) ? data.assets : [];

      const matchedAsset = IS_FIREFOX
        ? assets.find((a) => a && typeof a.name === 'string' && /\.xpi$/i.test(a.name))
        : (
          assets.find((a) => a && typeof a.name === 'string' && /\.zip$/i.test(a.name) && !/firefox/i.test(a.name)) ||
          assets.find((a) => a && typeof a.name === 'string' && /\.zip$/i.test(a.name))
        );
      const assetName = matchedAsset ? matchedAsset.name : '';

      if (!body) {
        return {
          ok: false,
          version: remoteVer,
          body: '',
          publishedAt,
          assetName,
          fetchError: 'Release notes body was empty on GitHub.'
        };
      }

      try {
        const prevRes = await chrome.storage.local.get([UPDATE_CACHE_KEY]);
        const existing = (prevRes && prevRes[UPDATE_CACHE_KEY]) || {};
        await chrome.storage.local.set({
          [UPDATE_CACHE_KEY]: {
            ...existing,
            checkedAt: existing.checkedAt || Date.now(),
            latestVersion: remoteVer,
            releaseNotes: body,
            publishedAt,
            assetName
          }
        });
      } catch { }

      return {
        ok: true,
        version: remoteVer,
        body,
        publishedAt,
        assetName,
        fetchError: null
      };
    } catch {
      return {
        ok: false,
        version: remoteVer,
        body: '',
        publishedAt: '',
        assetName: '',
        fetchError: 'Network error while contacting GitHub Releases API.'
      };
    } finally {
      activeChangelogPromise = null;
    }
  })();

  return activeChangelogPromise;
}

async function performUpdateCheck(forceCheck = false) {
  if (!forceCheck) {
    try {
      const res = await chrome.storage.local.get([UPDATE_CACHE_KEY]);
      const info = res && res[UPDATE_CACHE_KEY];
      if (
        info &&
        info.checkedAt &&
        Date.now() - info.checkedAt < UPDATE_CACHE_TTL_MS &&
        info.latestVersion
      ) {
        const hasUpdate = isNewerSemver(LOCAL_EXT_VERSION, info.latestVersion);
        return {
          ok: true,
          localVersion: LOCAL_EXT_VERSION,
          latestVersion: info.latestVersion,
          hasUpdate,
          freshlyDetected: false,
          releaseNotes: info.releaseNotes || '',
          publishedAt: info.publishedAt || '',
          assetName: sanitizeBrowserAssetName(info.assetName)
        };
      }
    } catch { }
  }

  if (activeUpdateCheckPromise) {
    return activeUpdateCheckPromise;
  }

  activeUpdateCheckPromise = (async () => {
    try {
      const resp = await fetch(
        'https://raw.githubusercontent.com/ArvindSaini978/Filecrypt-Decryptor/master/browser-extension/manifest.json',
        { cache: 'no-store' }
      );
      if (!resp.ok) {
        return { ok: false, localVersion: LOCAL_EXT_VERSION, latestVersion: null, hasUpdate: false };
      }
      const remoteManifest = await resp.json();
      const remoteVer =
        remoteManifest && remoteManifest.version ? String(remoteManifest.version).trim() : '';
      if (!remoteVer) {
        return { ok: false, localVersion: LOCAL_EXT_VERSION, latestVersion: null, hasUpdate: false };
      }

      let prevInfo = null;
      try {
        const prevRes = await chrome.storage.local.get([UPDATE_CACHE_KEY]);
        prevInfo =
          prevRes && prevRes[UPDATE_CACHE_KEY] && typeof prevRes[UPDATE_CACHE_KEY] === 'object'
            ? prevRes[UPDATE_CACHE_KEY]
            : null;
      } catch { }

      const keepNotes = Boolean(prevInfo && prevInfo.latestVersion === remoteVer);
      const nextCache = {
        checkedAt: Date.now(),
        latestVersion: remoteVer
      };
      if (keepNotes) {
        if (prevInfo.releaseNotes) nextCache.releaseNotes = prevInfo.releaseNotes;
        if (prevInfo.publishedAt) nextCache.publishedAt = prevInfo.publishedAt;
        if (prevInfo.assetName) nextCache.assetName = sanitizeBrowserAssetName(prevInfo.assetName);
      }

      try {
        await chrome.storage.local.set({ [UPDATE_CACHE_KEY]: nextCache });
      } catch { }

      const hasUpdate = isNewerSemver(LOCAL_EXT_VERSION, remoteVer);
      if (hasUpdate && !nextCache.releaseNotes) {
        // Pre-warm release notes in the background
        fetchAndCacheReleaseChangelog(remoteVer, false).catch(() => { });
      }

      return {
        ok: true,
        localVersion: LOCAL_EXT_VERSION,
        latestVersion: remoteVer,
        hasUpdate,
        freshlyDetected: hasUpdate && (!prevInfo || prevInfo.latestVersion !== remoteVer),
        releaseNotes: nextCache.releaseNotes || '',
        publishedAt: nextCache.publishedAt || '',
        assetName: nextCache.assetName || ''
      };
    } catch {
      return { ok: false, localVersion: LOCAL_EXT_VERSION, latestVersion: null, hasUpdate: false };
    } finally {
      activeUpdateCheckPromise = null;
    }
  })();

  return activeUpdateCheckPromise;
}

// ============================================================================
// TOOLBAR ICON & BADGE VISUALS
// ============================================================================
async function getGrayIconImageData() {
  if (cachedGrayIcons) return cachedGrayIcons;
  try {
    const sizes = [16, 32, 48];
    const result = {};
    for (const size of sizes) {
      const res = await fetch(chrome.runtime.getURL(`icon/icon_${size}.png`));
      const blob = await res.blob();
      const bmp = await createImageBitmap(blob);
      const canvas = new OffscreenCanvas(size, size);
      const ctx = canvas.getContext('2d');
      ctx.drawImage(bmp, 0, 0, size, size);
      const imgData = ctx.getImageData(0, 0, size, size);
      const d = imgData.data;
      for (let i = 0; i < d.length; i += 4) {
        const lum = Math.round(0.299 * d[i] + 0.587 * d[i + 1] + 0.114 * d[i + 2]);
        d[i] = lum;
        d[i + 1] = lum;
        d[i + 2] = lum;
        d[i + 3] = Math.round(d[i + 3] * 0.72);
      }
      result[size] = imgData;
    }
    cachedGrayIcons = result;
    return result;
  } catch {
    return null;
  }
}

async function checkHasHostPermissions() {
  try {
    if (chrome.permissions && chrome.permissions.contains) {
      return await chrome.permissions.contains({ origins: FILECRYPT_URL_PATTERNS });
    }
  } catch { }
  return true;
}

async function applyActionVisuals(targetTabId, isEnabled, reasonText, missingPerms = false) {
  const tabTarget = Number.isInteger(targetTabId) && targetTabId >= 0 ? { tabId: targetTabId } : {};
  try {
    if (isEnabled && missingPerms) {
      await chrome.action.setBadgeBackgroundColor({ ...tabTarget, color: '#f59e0b' });
      await chrome.action.setBadgeText({ ...tabTarget, text: '!' });
      await chrome.action.setIcon({ ...tabTarget, path: ACTIVE_ICON_PATHS });
      await chrome.action.setTitle({
        ...tabTarget,
        title: 'Filecrypt Decryptor — Click to Grant Filecrypt Permission'
      });
      return;
    }

    await chrome.action.setBadgeText({ ...tabTarget, text: '' });
    if (isEnabled) {
      await chrome.action.setIcon({ ...tabTarget, path: ACTIVE_ICON_PATHS });
      await chrome.action.setTitle({
        ...tabTarget,
        title: 'Filecrypt Decryptor — Active'
      });
    } else {
      const grayData = await getGrayIconImageData();
      if (grayData) {
        await chrome.action.setIcon({ ...tabTarget, imageData: grayData });
      }
      await chrome.action.setTitle({
        ...tabTarget,
        title: reasonText || 'Filecrypt Decryptor — Paused'
      });
    }
  } catch {
    // Tab may have closed before action icon update completed
  }
}

async function updateActionIconForTab(tabId, tabUrl) {
  await ensurePowerStateLoaded();
  if (!Number.isInteger(tabId) || tabId < 0) return;

  if (!powerState.globalEnabled) {
    await applyActionVisuals(tabId, false, 'Filecrypt Decryptor — Disabled (All Tabs)');
    return;
  }

  const hasPerms = await checkHasHostPermissions();
  if (!hasPerms) {
    await applyActionVisuals(tabId, true, null, true);
    return;
  }

  const info = parseFilecryptUrlInfo(tabUrl);
  if (!info.isFilecrypt) {
    await applyActionVisuals(tabId, true);
    return;
  }

  const enabled = isEffectiveTabEnabled(tabId, tabUrl);
  const pauseLabel = info.isContainer
    ? `Filecrypt Decryptor — Paused on Container ${info.containerId}`
    : 'Filecrypt Decryptor — Paused on This Tab';
  await applyActionVisuals(tabId, enabled, pauseLabel);
}

async function syncAllTabActionIcons() {
  await ensurePowerStateLoaded();
  const hasPerms = await checkHasHostPermissions();
  await applyActionVisuals(
    null,
    powerState.globalEnabled,
    'Filecrypt Decryptor — Disabled (All Tabs)',
    !hasPerms
  );

  try {
    const fcTabs = await chrome.tabs.query({ url: FILECRYPT_URL_PATTERNS });
    await Promise.allSettled(
      fcTabs
        .filter((t) => t && Number.isInteger(t.id))
        .map((t) => updateActionIconForTab(t.id, t.url))
    );
  } catch { }

  try {
    const activeTabs = await chrome.tabs.query({ active: true });
    await Promise.allSettled(
      activeTabs
        .filter((t) => t && Number.isInteger(t.id))
        .map((t) => updateActionIconForTab(t.id, t.url))
    );
  } catch { }
}

// ============================================================================
// DNR SESSION RULES & TAB RECONCILIATION
// ============================================================================
async function isAdBlockSettingEnabled() {
  try {
    const res = await chrome.storage.local.get(['fc_settings']);
    const s = res && res.fc_settings;
    if (s && typeof s === 'object' && typeof s.blockAds === 'boolean') {
      return s.blockAds;
    }
  } catch { }
  return true;
}

async function ensureBaseAndAdRules(forceRebuild = false) {
  await ensurePowerStateLoaded();
  const blockAdsEnabled = await isAdBlockSettingEnabled();

  const allPossibleIds = [
    RULE_ID_BASE_UNFRAME,
    RULE_ID_MAIN_CSP_STRIP,
    ...AD_KEYWORDS.map((_, idx) => AD_RULE_BASE_ID + idx)
  ];

  // When globally disabled, remove all base & ad DNR rules
  if (!powerState.globalEnabled) {
    baseRulesPromise = null;
    try {
      await chrome.declarativeNetRequest.updateSessionRules({
        removeRuleIds: allPossibleIds
      });
    } catch { }
    return;
  }

  const expectedIds = blockAdsEnabled
    ? allPossibleIds
    : [RULE_ID_BASE_UNFRAME];

  if (baseRulesPromise && !forceRebuild) {
    return baseRulesPromise;
  }

  const run = (async () => {
    try {
      if (!forceRebuild) {
        const existingRules = await chrome.declarativeNetRequest.getSessionRules();
        const existingIdSet = new Set(existingRules.map((r) => r.id));
        const allPresent = expectedIds.every((id) => existingIdSet.has(id));
        const noExtraAdRules = blockAdsEnabled || !existingIdSet.has(AD_RULE_BASE_ID);
        if (allPresent && noExtraAdRules) return;
      }

      const unframeRule = {
        id: RULE_ID_BASE_UNFRAME,
        priority: 50,
        action: {
          type: 'modifyHeaders',
          requestHeaders: [
            { header: 'Sec-Fetch-Mode', operation: 'set', value: 'navigate' },
            { header: 'Sec-Fetch-Dest', operation: 'set', value: 'document' },
            { header: 'Sec-Fetch-Site', operation: 'set', value: 'same-origin' },
            { header: 'Sec-Fetch-User', operation: 'set', value: '?1' },
            { header: 'Upgrade-Insecure-Requests', operation: 'set', value: '1' }
          ],
          responseHeaders: [
            { header: 'x-frame-options', operation: 'remove' },
            { header: 'content-security-policy', operation: 'remove' },
            { header: 'cross-origin-opener-policy', operation: 'remove' },
            { header: 'cross-origin-embedder-policy', operation: 'remove' },
            { header: 'cross-origin-resource-policy', operation: 'remove' }
          ]
        },
        condition: {
          regexFilter: '^https?://([a-z0-9-]+\\.)*filecrypt\\.[a-z]+/(Link|Go)/',
          resourceTypes: ['sub_frame']
        }
      };

      const adAndCspRules = blockAdsEnabled
        ? [
          {
            id: RULE_ID_MAIN_CSP_STRIP,
            priority: 500,
            action: {
              type: 'modifyHeaders',
              responseHeaders: [
                { header: 'content-security-policy', operation: 'remove' },
                { header: 'content-security-policy-report-only', operation: 'remove' }
              ]
            },
            condition: {
              requestDomains: FILECRYPT_DOMAINS,
              resourceTypes: ['main_frame']
            }
          },
          ...AD_KEYWORDS.map((kw, idx) => ({
            id: AD_RULE_BASE_ID + idx,
            priority: 300,
            action: { type: 'block' },
            condition: {
              urlFilter: `*${kw}*`,
              initiatorDomains: FILECRYPT_DOMAINS
            }
          }))
        ]
        : [];

      await chrome.declarativeNetRequest.updateSessionRules({
        removeRuleIds: allPossibleIds,
        addRules: [unframeRule, ...adAndCspRules]
      });
    } catch (err) {
      baseRulesPromise = null;
      console.error('[FC-BG] Base/Ad DNR rule error:', err);
    }
  })();

  baseRulesPromise = run;
  return run;
}

async function deactivateTab(tabId) {
  if (!Number.isInteger(tabId) || tabId < 0) return;
  cleanupJobsForTab(tabId);
  try {
    await chrome.tabs.sendMessage(tabId, { type: 'FC_DEACTIVATE' });
  } catch { }
}

async function injectIntoTab(tabId, tabUrl) {
  await ensurePowerStateLoaded();
  if (!Number.isInteger(tabId) || tabId < 0) return;
  if (injectingTabs.has(tabId)) {
    try { await injectingTabs.get(tabId); } catch { }
  }
  if (tabUrl && !isInjectableFilecryptUrl(tabUrl)) return;
  if (!isEffectiveTabEnabled(tabId, tabUrl)) return;
  if (!(await checkHasHostPermissions())) return;

  const runPromise = (async () => {
    try {
      try {
        const pong = await chrome.tabs.sendMessage(tabId, { type: 'FC_PING' });
        if (pong && pong.ok && pong.active) {
          return;
        }
      } catch { }

      if (!isEffectiveTabEnabled(tabId, tabUrl)) return;

      await chrome.scripting.executeScript({
        target: { tabId },
        files: ['page-shield.js'],
        world: 'MAIN'
      });

      if (!isEffectiveTabEnabled(tabId, tabUrl)) return;

      await chrome.scripting.executeScript({
        target: { tabId },
        files: ['content.js'],
        world: 'ISOLATED'
      });
    } catch {
      // Tab closed, navigated away, discarded, or restricted
    } finally {
      injectingTabs.delete(tabId);
    }
  })();

  injectingTabs.set(tabId, runPromise);
  return runPromise;
}

async function reconcileAllFilecryptTabs() {
  await ensurePowerStateLoaded();
  await ensureBaseAndAdRules(false);
  await syncAllTabActionIcons();

  try {
    const tabs = await chrome.tabs.query({ url: FILECRYPT_URL_PATTERNS });
    await Promise.allSettled(
      tabs
        .filter((tab) => tab && Number.isInteger(tab.id) && !tab.discarded)
        .map(async (tab) => {
          const enabled = isEffectiveTabEnabled(tab.id, tab.url);
          if (enabled && isInjectableFilecryptUrl(tab.url)) {
            await injectIntoTab(tab.id, tab.url);
          } else if (!enabled) {
            await deactivateTab(tab.id);
          }
        })
    );
  } catch (err) {
    console.error('[FC-BG] Tab reconciliation error:', err);
  }
}

function enqueuePowerOp(asyncFn) {
  const next = powerOpChain.then(asyncFn, asyncFn);
  powerOpChain = next.catch(() => { });
  return next;
}

function cleanupJobsForTab(targetTabId) {
  if (!Number.isInteger(targetTabId) || targetTabId < 0) return;
  const removeRuleIds = [];
  for (const [jobId, job] of activeJobs.entries()) {
    if (job.tabId !== targetTabId) continue;
    activeJobs.delete(jobId);
    if (job.ruleId) removeRuleIds.push(job.ruleId);
    if (Array.isArray(job.waiters) && job.waiters.length > 0) {
      const waiters = job.waiters;
      job.waiters = [];
      for (const w of waiters) {
        try {
          w({ url: null, reason: 'Cancelled', logs: job.logs });
        } catch { }
      }
    }
  }
  if (removeRuleIds.length > 0) {
    chrome.declarativeNetRequest
      .updateSessionRules({ removeRuleIds })
      .catch(() => { });
  }
}

async function bootBackground(forceRebuildRules = false) {
  await ensurePowerStateLoaded();
  await ensureBaseAndAdRules(forceRebuildRules);
  await reconcileAllFilecryptTabs();
}

bootBackground(false);
chrome.runtime.onStartup.addListener(() => bootBackground(false));
chrome.runtime.onInstalled.addListener(() => bootBackground(true));

if (chrome.permissions && chrome.permissions.onAdded) {
  chrome.permissions.onAdded.addListener(() => {
    enqueuePowerOp(async () => {
      await ensureBaseAndAdRules(true);
      await reconcileAllFilecryptTabs();
    });
  });
}
if (chrome.permissions && chrome.permissions.onRemoved) {
  chrome.permissions.onRemoved.addListener(() => {
    enqueuePowerOp(async () => {
      await syncAllTabActionIcons();
    });
  });
}

// Handle storage wipes (Ctrl+Shift+Del), ad-shield setting toggles, or external power state changes
chrome.storage.onChanged.addListener((changes, areaName) => {
  if (areaName !== 'local' || !changes) return;
  if ('fc_settings' in changes) {
    enqueuePowerOp(async () => {
      await ensureBaseAndAdRules(true);
    });
  }
  if (!(POWER_STORAGE_KEY in changes)) return;
  enqueuePowerOp(async () => {
    await ensurePowerStateLoaded();
    const rawNew = changes[POWER_STORAGE_KEY].newValue;
    const nextState = normalizePowerState(rawNew);
    if (rawNew !== undefined && isSamePowerState(powerState, nextState)) {
      return;
    }
    powerState = nextState;
    if (rawNew === undefined) {
      await persistPowerState();
    }
    await reconcileAllFilecryptTabs();
  });
});

// Keep toolbar icon & BFCache tabs synced on tab navigation / URL updates
chrome.tabs.onUpdated.addListener(async (tabId, changeInfo, tab) => {
  if (!tab) return;
  if (changeInfo.status === 'loading') {
    cleanupJobsForTab(tabId);
  }
  await ensurePowerStateLoaded();
  const info = parseFilecryptUrlInfo(tab.url);

  // If a tab had a non-container pause and navigated off Filecrypt entirely, clear its tab pause
  if (changeInfo.url && !info.isFilecrypt && disabledTabIds.has(tabId)) {
    disabledTabIds.delete(tabId);
    persistDisabledTabsSession();
  }

  if (changeInfo.url || changeInfo.status === 'complete') {
    updateActionIconForTab(tabId, tab.url);
  }

  if ((changeInfo.status === 'complete' || (changeInfo.url && tab.status === 'complete')) && !tab.discarded && info.isInjectable) {
    if (isEffectiveTabEnabled(tabId, tab.url)) {
      injectIntoTab(tabId, tab.url);
    } else {
      deactivateTab(tabId);
    }
  }
});

// Update toolbar icon whenever user switches active tab
chrome.tabs.onActivated.addListener(async (activeInfo) => {
  if (!activeInfo || !Number.isInteger(activeInfo.tabId)) return;
  try {
    const tab = await chrome.tabs.get(activeInfo.tabId);
    await updateActionIconForTab(activeInfo.tabId, tab ? tab.url : null);
  } catch { }
});

// Lifecycle port for instant disable detection in open tabs
chrome.runtime.onConnect.addListener((port) => {
  if (port && port.name === 'fc-lifecycle') {
    port.onDisconnect.addListener(() => { });
  }
});

// Clean up orphaned jobs, DNR rules & session tab pauses when a tab closes
chrome.tabs.onRemoved.addListener((closedTabId) => {
  cleanupJobsForTab(closedTabId);
  if (disabledTabIds.has(closedTabId)) {
    disabledTabIds.delete(closedTabId);
    persistDisabledTabsSession();
  }
});

// ============================================================================
// PARALLEL WEBREQUEST REDIRECT CATCHERS
// ============================================================================
function isExternalHostUrl(candidate) {
  if (!candidate) return false;
  try {
    const u = new URL(candidate);
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return false;
    const h = u.hostname.toLowerCase();
    if (
      h.includes('filecrypt.') ||
      h.includes('cloudflare.com') ||
      h.includes('cutcaptcha.')
    ) {
      return false;
    }
    return true;
  } catch {
    return false;
  }
}

function stripHash(u) {
  return (u || '').split('#')[0];
}

function findMatchingJob(details) {
  const cleanDetailUrl = stripHash(details.url);

  // 1) Exact match by goUrl or linkUrl (100% unique for 2x-4x parallel workers)
  for (const job of activeJobs.values()) {
    if (job.tabId !== details.tabId) continue;
    if (
      (job.goUrl && stripHash(job.goUrl) === cleanDetailUrl) ||
      (job.linkUrl && stripHash(job.linkUrl) === cleanDetailUrl)
    ) {
      if (details.type === 'sub_frame' && details.frameId > 0) {
        job.frameId = details.frameId;
      }
      return job;
    }
  }

  // 2) Match by sub_frame frameId
  if (details.frameId && details.frameId > 0) {
    for (const job of activeJobs.values()) {
      if (job.tabId === details.tabId && job.frameId === details.frameId) {
        return job;
      }
    }
  }

  // 3) Fallback if only 1 unresolved job exists in this tab
  const tabJobs = Array.from(activeJobs.values()).filter(
    (j) => j.tabId === details.tabId && !j.resolvedUrl
  );
  if (tabJobs.length === 1) {
    return tabJobs[0];
  }
  return null;
}

// 1. PRIMARY PARALLEL CATCHER: onBeforeRedirect on Filecrypt /Go/* -> external URL
chrome.webRequest.onBeforeRedirect.addListener(
  (details) => {
    const job = findMatchingJob(details);
    if (!job) return;

    if (details.redirectUrl && isExternalHostUrl(details.redirectUrl)) {
      job.logs.push({
        step: 'ON_BEFORE_REDIRECT',
        type: details.type,
        status: details.statusCode,
        toHost: new URL(details.redirectUrl).hostname
      });
      job.resolve(details.redirectUrl, `Captured onBeforeRedirect (${details.type})`);
    }
  },
  { urls: FILECRYPT_URL_PATTERNS }
);

// 2. SECONDARY CATCHER: onHeadersReceived on Filecrypt /Go/* reads raw Location header
function onHeadersReceivedHandler(details) {
  const job = findMatchingJob(details);
  if (!job) return;

  let locationVal = null;
  let cfMitigated = null;

  if (details.responseHeaders) {
    for (const h of details.responseHeaders) {
      const name = h.name.toLowerCase();
      if (name === 'location' && h.value) {
        try {
          locationVal = new URL(h.value, details.url).href;
        } catch {
          locationVal = h.value;
        }
      } else if (name === 'cf-mitigated') {
        cfMitigated = h.value;
      }
    }
  }

  if (details.url.includes('/Link/') || details.url.includes('/Go/')) {
    job.logs.push({
      step: 'WEBREQ_HEADERS',
      type: details.type,
      status: details.statusCode,
      hasLocation: Boolean(locationVal),
      cfMitigated
    });
  }

  if (locationVal && isExternalHostUrl(locationVal)) {
    job.resolve(locationVal, `Captured 302 Location header (${details.type})`);
  }
}

try {
  chrome.webRequest.onHeadersReceived.addListener(
    onHeadersReceivedHandler,
    { urls: FILECRYPT_URL_PATTERNS },
    ['responseHeaders', 'extraHeaders']
  );
} catch {
  // Firefox does not support 'extraHeaders' and exposes Location with ['responseHeaders']
  chrome.webRequest.onHeadersReceived.addListener(
    onHeadersReceivedHandler,
    { urls: FILECRYPT_URL_PATTERNS },
    ['responseHeaders']
  );
}

// ============================================================================
// RUNTIME MESSAGE HANDLERS
// ============================================================================
async function buildPopupStateSnapshot(reqTabId) {
  await ensurePowerStateLoaded();
  const hasHostPermissions = await checkHasHostPermissions();
  let tab = null;
  if (Number.isInteger(reqTabId) && reqTabId >= 0) {
    try {
      tab = await chrome.tabs.get(reqTabId);
    } catch { }
  }
  if (!tab) {
    try {
      const [activeTab] = await chrome.tabs.query({ active: true, currentWindow: true });
      tab = activeTab || null;
    } catch { }
  }

  const tabId = tab && Number.isInteger(tab.id) ? tab.id : -1;
  const tabUrl = tab && typeof tab.url === 'string' ? tab.url : '';
  const info = parseFilecryptUrlInfo(tabUrl);
  const targetPaused = info.isFilecrypt ? isTargetPaused(tabId, tabUrl) : false;
  const effectiveEnabled = info.isFilecrypt ? (powerState.globalEnabled && !targetPaused) : false;

  return {
    ok: true,
    hasHostPermissions,
    globalEnabled: powerState.globalEnabled,
    tabId,
    isFilecrypt: info.isFilecrypt,
    isCloudflare: info.isCloudflare,
    isContainer: info.isContainer,
    containerKey: info.containerKey,
    containerId: info.containerId,
    targetEnabled: !targetPaused,
    effectiveEnabled
  };
}

chrome.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  const senderTabId = sender && sender.tab && Number.isInteger(sender.tab.id) ? sender.tab.id : -1;
  const senderUrl = (msg && msg.url) || (sender && sender.tab && sender.tab.url) || '';

  if (msg && msg.type === 'CHECK_FOR_UPDATES') {
    performUpdateCheck(Boolean(msg.forceCheck))
      .then((res) => sendResponse(res))
      .catch((err) => sendResponse({ ok: false, error: String(err) }));
    return true;
  }

  if (msg && msg.type === 'GET_RELEASE_CHANGELOG') {
    fetchAndCacheReleaseChangelog(msg.remoteVer, Boolean(msg.forceNetwork))
      .then((res) => sendResponse(res))
      .catch((err) => sendResponse({ ok: false, fetchError: String(err) }));
    return true;
  }

  if (msg && msg.type === 'CHECK_TAB_POWER') {
    ensurePowerStateLoaded()
      .then(async () => {
        const enabled = isEffectiveTabEnabled(senderTabId, senderUrl);
        await updateActionIconForTab(senderTabId, senderUrl);
        sendResponse({
          ok: true,
          enabled,
          globalEnabled: powerState.globalEnabled
        });
      })
      .catch(() => sendResponse({ ok: true, enabled: true, globalEnabled: true }));
    return true;
  }

  if (msg && msg.type === 'GET_POPUP_STATE') {
    buildPopupStateSnapshot(msg.tabId)
      .then((snap) => sendResponse(snap))
      .catch((err) => sendResponse({ ok: false, error: String(err) }));
    return true;
  }

  if (msg && msg.type === 'SET_GLOBAL_POWER') {
    enqueuePowerOp(async () => {
      await ensurePowerStateLoaded();
      powerState.globalEnabled = Boolean(msg.enabled);
      await persistPowerState();
      await reconcileAllFilecryptTabs();
      return buildPopupStateSnapshot(msg.tabId);
    })
      .then((snap) => sendResponse(snap))
      .catch((err) => sendResponse({ ok: false, error: String(err) }));
    return true;
  }

  if (msg && msg.type === 'SET_TARGET_POWER') {
    enqueuePowerOp(async () => {
      await ensurePowerStateLoaded();
      const targetEnabled = Boolean(msg.enabled);
      const targetTabId = Number.isInteger(msg.tabId) ? msg.tabId : -1;
      let tab = null;
      if (targetTabId >= 0) {
        try { tab = await chrome.tabs.get(targetTabId); } catch { }
      }
      const tabUrl = (tab && tab.url) || msg.url || '';
      const info = parseFilecryptUrlInfo(tabUrl);

      if (info.isContainer && info.containerKey) {
        if (targetEnabled) {
          delete powerState.disabledContainers[info.containerKey];
        } else {
          powerState.disabledContainers[info.containerKey] = {
            ts: Date.now(),
            id: info.containerId || info.containerKey.slice('container:'.length).toUpperCase()
          };
          powerState = normalizePowerState(powerState);
        }
        await persistPowerState();
      } else if (info.isFilecrypt && targetTabId >= 0) {
        if (targetEnabled) {
          disabledTabIds.delete(targetTabId);
        } else {
          disabledTabIds.add(targetTabId);
        }
        await persistDisabledTabsSession();
      }

      await reconcileAllFilecryptTabs();
      return buildPopupStateSnapshot(targetTabId);
    })
      .then((snap) => sendResponse(snap))
      .catch((err) => sendResponse({ ok: false, error: String(err) }));
    return true;
  }

  if (msg && msg.type === 'START_JOB') {
    const ruleId = nextJobRuleId();
    const job = {
      jobId: msg.jobId,
      tabId: senderTabId,
      ruleId,
      linkUrl: msg.linkUrl,
      goUrl: null,
      frameId: null,
      logs: [],
      resolvedUrl: null,
      resolvedReason: null,
      waiters: [],
      resolve(url, reason) {
        if (this.resolvedUrl) return;
        this.resolvedUrl = url;
        this.resolvedReason = reason;
        for (const w of this.waiters) {
          w({ url, reason, logs: this.logs });
        }
        this.waiters = [];
      }
    };
    activeJobs.set(msg.jobId, job);
    sendResponse({ ok: true, jobId: msg.jobId, ruleId });
    return false;
  }

  if (msg && msg.type === 'BIND_GO_URL') {
    const job = activeJobs.get(msg.jobId);
    if (!job) {
      sendResponse({ ok: false, error: 'Job not found' });
      return false;
    }
    const rawGoUrl = typeof msg.goUrl === 'string' ? msg.goUrl.trim() : '';
    if (!/^https?:\/\//i.test(rawGoUrl)) {
      sendResponse({ ok: false, error: 'Invalid goUrl' });
      return false;
    }
    job.goUrl = rawGoUrl;

    chrome.declarativeNetRequest
      .updateSessionRules({
        removeRuleIds: [job.ruleId],
        addRules: [
          {
            id: job.ruleId,
            priority: 250,
            action: {
              type: 'modifyHeaders',
              requestHeaders: [
                { header: 'Referer', operation: 'set', value: msg.refererUrl },
                { header: 'Sec-Fetch-Mode', operation: 'set', value: 'navigate' },
                { header: 'Sec-Fetch-Dest', operation: 'set', value: 'document' },
                { header: 'Sec-Fetch-Site', operation: 'set', value: 'same-origin' },
                { header: 'Sec-Fetch-User', operation: 'set', value: '?1' },
                { header: 'Upgrade-Insecure-Requests', operation: 'set', value: '1' }
              ]
            },
            condition: {
              urlFilter: rawGoUrl,
              resourceTypes: ['xmlhttprequest', 'sub_frame', 'other']
            }
          }
        ]
      })
      .then(() => {
        // Guard against race where END_JOB / cleanupJobsForTab ran while updateSessionRules was in flight
        if (activeJobs.get(msg.jobId) !== job) {
          chrome.declarativeNetRequest
            .updateSessionRules({ removeRuleIds: [job.ruleId] })
            .catch(() => { });
          sendResponse({ ok: false, error: 'Job ended before rule bound' });
          return;
        }
        sendResponse({ ok: true });
      })
      .catch((err) => sendResponse({ ok: false, error: String(err) }));
    return true;
  }

  if (msg && msg.type === 'WAIT_JOB_RESULT') {
    const job = activeJobs.get(msg.jobId);
    if (!job) {
      sendResponse({ ok: false, error: 'Job not found', logs: [] });
      return false;
    }
    if (job.resolvedUrl) {
      sendResponse({
        ok: true,
        url: job.resolvedUrl,
        reason: job.resolvedReason,
        logs: job.logs
      });
      return false;
    }

    const timeoutMs = msg.timeoutMs || 6000;
    let done = false;
    const timer = setTimeout(() => {
      if (done) return;
      done = true;
      sendResponse({
        ok: Boolean(job.resolvedUrl),
        url: job.resolvedUrl || null,
        reason: 'Timeout waiting for redirect',
        logs: job.logs
      });
    }, timeoutMs);

    job.waiters.push((res) => {
      if (done) return;
      done = true;
      clearTimeout(timer);
      sendResponse({
        ok: Boolean(res && res.url),
        url: res ? res.url : null,
        reason: res ? res.reason : 'Cancelled',
        logs: res ? res.logs : job.logs
      });
    });
    return true;
  }

  if (msg && msg.type === 'END_JOB') {
    const job = activeJobs.get(msg.jobId);
    const logs = job ? job.logs : [];
    if (job) {
      activeJobs.delete(msg.jobId);
      chrome.declarativeNetRequest
        .updateSessionRules({ removeRuleIds: [job.ruleId] })
        .catch(() => { });
    }
    sendResponse({ ok: true, logs });
    return false;
  }

  if (msg && msg.type === 'CANCEL_TAB_JOBS') {
    cleanupJobsForTab(senderTabId);
    sendResponse({ ok: true });
    return false;
  }
});