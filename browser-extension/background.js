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

const RULE_ID_BASE_UNFRAME = 900;
const AD_RULE_BASE_ID = 910;
const JOB_RULE_BASE_ID = 2000;

const FILECRYPT_URL_PATTERNS = [
  '*://*.filecrypt.cc/*',
  '*://*.filecrypt.to/*',
  '*://*.filecrypt.co/*',
  '*://*.filecrypt.org/*',
  '*://*.filecrypt.is/*'
];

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
  'muh2.php'
];

const activeJobs = new Map();
let ruleSlotCounter = 0;

const FILECRYPT_DOMAINS = [
  'filecrypt.cc',
  'filecrypt.to',
  'filecrypt.co',
  'filecrypt.org',
  'filecrypt.is'
];

const injectingTabs = new Set();
let baseRulesPromise = null;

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

function isInjectableFilecryptUrl(url) {
  if (!url || typeof url !== 'string') return false;
  try {
    const u = new URL(url);
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return false;
    if (u.search.includes('__cf_chl_') || u.pathname.startsWith('/cdn-cgi/')) {
      return false;
    }
    const host = u.hostname.toLowerCase();
    return FILECRYPT_DOMAINS.some((d) => host === d || host.endsWith(`.${d}`));
  } catch {
    return false;
  }
}

async function ensureBaseAndAdRules(forceRebuild = false) {
  if (baseRulesPromise && !forceRebuild) {
    return baseRulesPromise;
  }

  const run = (async () => {
    try {
      const expectedIds = [
        RULE_ID_BASE_UNFRAME,
        ...AD_KEYWORDS.map((_, idx) => AD_RULE_BASE_ID + idx)
      ];

      // Avoid tearing down & re-adding live DNR rules on every 30s MV3 SW wake
      if (!forceRebuild) {
        const existingRules = await chrome.declarativeNetRequest.getSessionRules();
        const existingIdSet = new Set(existingRules.map((r) => r.id));
        const allPresent = expectedIds.every((id) => existingIdSet.has(id));
        if (allPresent) return;
      }

      const addRules = [
        {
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
      ];

      await chrome.declarativeNetRequest.updateSessionRules({
        removeRuleIds: expectedIds,
        addRules: addRules
      });
    } catch (err) {
      baseRulesPromise = null;
      console.error('[FC-BG] Base/Ad DNR rule error:', err);
    }
  })();

  baseRulesPromise = run;
  return run;
}

async function injectIntoTab(tabId, tabUrl) {
  if (!Number.isInteger(tabId) || tabId < 0 || injectingTabs.has(tabId)) return;
  if (tabUrl && !isInjectableFilecryptUrl(tabUrl)) return;

  injectingTabs.add(tabId);
  try {
    // Ping first: if an active content.js is already mounted (e.g., SW woke from idle), skip
    try {
      const pong = await chrome.tabs.sendMessage(tabId, { type: 'FC_PING' });
      if (pong && pong.ok && pong.active) {
        return;
      }
    } catch {
      // No active receiver in this tab — proceed with live injection
    }

    await chrome.scripting.executeScript({
      target: { tabId },
      files: ['page-shield.js'],
      world: 'MAIN'
    });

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
}

async function injectIntoExistingTabs() {
  try {
    const tabs = await chrome.tabs.query({ url: FILECRYPT_URL_PATTERNS });
    await Promise.allSettled(
      tabs
        .filter((tab) => tab && Number.isInteger(tab.id) && !tab.discarded && isInjectableFilecryptUrl(tab.url))
        .map((tab) => injectIntoTab(tab.id, tab.url))
    );
  } catch (err) {
    console.error('[FC-BG] Existing tab injection error:', err);
  }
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
  await ensureBaseAndAdRules(forceRebuildRules);
  await injectIntoExistingTabs();
}

bootBackground(false);
chrome.runtime.onStartup.addListener(() => bootBackground(false));
chrome.runtime.onInstalled.addListener(() => bootBackground(true));

// Catch BFCache restores of Filecrypt tabs opened while the extension was OFF
chrome.tabs.onUpdated.addListener((tabId, changeInfo, tab) => {
  if (changeInfo.status !== 'complete') return;
  if (!tab || tab.discarded || !isInjectableFilecryptUrl(tab.url)) return;
  injectIntoTab(tabId, tab.url);
});

// Lifecycle port for instant disable detection in open tabs
chrome.runtime.onConnect.addListener((port) => {
  if (port && port.name === 'fc-lifecycle') {
    port.onDisconnect.addListener(() => {
      // Passive; active job cleanup happens on CANCEL_TAB_JOBS or tabs.onRemoved
    });
  }
});

// Clean up any orphaned jobs & DNR rules when a tab closes mid-decryption
chrome.tabs.onRemoved.addListener((closedTabId) => {
  cleanupJobsForTab(closedTabId);
});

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
chrome.webRequest.onHeadersReceived.addListener(
  (details) => {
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
  },
  { urls: FILECRYPT_URL_PATTERNS },
  ['responseHeaders', 'extraHeaders']
);

chrome.runtime.onMessage.addListener((msg, sender, sendResponse) => {
  const tabId = sender && sender.tab ? sender.tab.id : -1;

  if (msg && msg.type === 'START_JOB') {
    const ruleId = nextJobRuleId();
    const job = {
      jobId: msg.jobId,
      tabId,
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
    job.goUrl = msg.goUrl;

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
              urlFilter: msg.goUrl,
              resourceTypes: ['xmlhttprequest', 'sub_frame', 'other']
            }
          }
        ]
      })
      .then(() => sendResponse({ ok: true }))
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
    cleanupJobsForTab(tabId);
    sendResponse({ ok: true });
    return false;
  }
});