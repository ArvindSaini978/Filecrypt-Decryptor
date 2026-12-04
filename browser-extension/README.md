<div align="center">
  <img src="icon/icon_128.png" alt="Filecrypt Decryptor Icon" width="110" />
  <h1>Filecrypt Decryptor — Browser Extension v1.1.0</h1>
  <p>A high-performance, in-page link decryptor and parallel resolver for Filecrypt containers (Manifest V3) featuring native WebCrypto AES-128-CBC Instant Click'n'Load (CNL) decryption, a zero-tab parallel invisible resolver, multi-layer ad/popup/audio blocking, a 3-tab toolbar popup with instant Live Turn ON/OFF, and a modern dark glassmorphic UI.</p>
  <p>
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.1.0"><b>⬇ Download Browser Extension (v1.1.0)</b></a>
    &nbsp;•&nbsp;
    <a href="../README.md"><b>🖥 Standalone Windows CLI App (v2.1.0)</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE"><b>GPL-3.0 License</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/issues"><b>Report Issue</b></a>
  </p>
</div>

## 📸 Screenshots

<div align="center">
  <img alt="ext_demo" src="../assets/ext_demo.webp" />
  <hr/>
  <img alt="ext_preview_1" src="../assets/ext_preview_1.png" />
</div>

---

## ✨ Key Features

- **⚡ Instant WebCrypto AES-128 CNL (`⚡ Instant CNL` / `⚡ Hybrid`):** Decrypts Click'n'Load payloads (`CNLPOP` & CNL2 forms) in **0.00s** directly in browser memory with smart multi-mirror host matching.
- **👻 Zero-Tab Parallel Invisible Resolver (`1x` – `4x`):** Resolves `/Link/` ➔ `/Go/` redirects silently without opening tabs, using dynamic DNR rules, `webRequest` 302 capture, and an off-screen fallback.
- **🎛️ 3-Tab Toolbar Popup & Live Turn ON / OFF:** Toggle globally or per-container/per-tab (surviving Captcha reloads) with instant live mount/teardown on open tabs and a dynamic grayscale icon when paused.
- **🎨 Dark Glassmorphic UI Overhaul:** Replaces Filecrypt's default layout with a sticky toolbar, compact mode pills, host-colored buttons, episode dividers (`S01E01`), 60 FPS row pinning, and SVG status icons.
- **🛡️ Multi-Layer Ad, Popup & Audio Shield:** Combines `page-shield.js` (`MAIN` world) and DNR rules to block `window.open` popups, ad audio, shadow-DOM click-jackers, and fake Captcha links—reversibly on disable.
- **⏳ Floating Captcha Waiting Overlay:** Hides trap links on Filecrypt/CutCaptcha pages and shows a clean bottom-right status card until the container table loads.
- **🔁 Auto-Retry & 2s Hold Force Re-Decrypt:** Retries transient failures automatically, adds one-click **`↻ Retry Failed`**, and supports a **2-second hold on `✓ Decrypted`** to force fresh manual re-decryption.
- **🌐 `CDN Pixeldrain` Switcher & Batch Copy:** Auto-adds `CDN Pixeldrain` (`cdn.pixeldrain.eu.cc`) when Pixeldrain links are present, plus batch **`📋 Copy Links`** and per-row **`⚡ Decrypt`** / **`📋 Copy`**.
- **⚙️ Viewport-Safe Settings, Live Sync & Restore Defaults:** Floating popover (zero page-height jump, slim scroll, smart auto-close) with live multi-tab sync, `Ctrl+Shift+Del` wipe resilience, and **2s hold `↺ Restore Default Settings`**.
- **★ Update Checker & "What's New" Modal:** Checks GitHub Releases (4-hour cache) and opens an in-page glassmorphic **"What's New"** changelog modal with direct download links whenever a new version ships.

---

## ⚡ Manifest V3 Engine Architecture

- **🚀 Pure Vanilla JavaScript (Zero Dependencies):** Built with 100% native browser APIs (`crypto.subtle`, `declarativeNetRequest`, `webRequest`, `scripting`, `OffscreenCanvas`, and `chrome.storage`) with zero third-party libraries, analytics, or tracking (only optional read-only GitHub release checks when **Check for Updates** is enabled).
- **🔌 Dual-World Content Script Isolation & Clean Teardown:** Runs `page-shield.js` in the `MAIN` world at `document_start` to intercept popups, ad audio, and timers immediately, while `content.js` runs in an isolated world at `document_end` with deterministic `AbortController` teardown—eliminating `Extension context invalidated` errors on reload and reverting 100% cleanly when toggled OFF.
- **🛡️ Cloudflare Turnstile & Security Check Guard:** Scopes header modification rules strictly to `/Link/` and `/Go/` sub-frames so Cloudflare `/cdn-cgi/` verification challenges pass without interference.
- **🌐 Broad Chromium & Domain Compatibility:** Works on **Google Chrome**, **Microsoft Edge**, **Brave Browser**, **Chromium**, **Opera**, and **Vivaldi** (v102+) across `filecrypt.cc`, `filecrypt.to`, `filecrypt.co`, `filecrypt.org`, and `filecrypt.is`.

> *Note: Looking for the standalone Windows desktop app with `.txt` file saving? See the [**Go Native CLI App (`v2.1.0`)**](../README.md) in the root repository.*

---

## 🚀 Quick Start

### Option 1: Install from Release `.zip` (Recommended)
1. Go to the [**`ext-v1.1.0` Release Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.1.0) and download the extension `.zip` archive.
2. Extract the `.zip` archive to a permanent folder on your PC.
3. Open your browser's Extensions page (`chrome://extensions/`, `edge://extensions/`, or `brave://extensions/`).
4. Enable **Developer mode**, click **Load unpacked**, and select the extracted **`browser-extension`** folder (the folder containing `manifest.json`)!
> **Note:** Keep the extracted folder in a permanent location (such as `Documents` or `AppData`) so the browser can load it on startup. To update later, simply extract and replace the folder contents, then click **↻ Reload** on your browser's Extensions page.

### Option 2: Install from Source Code (Git Clone)
```powershell
git clone https://github.com/ArvindSaini978/Filecrypt-Decryptor.git
```
Then open `chrome://extensions/` (or `edge://extensions/` / `brave://extensions/`), enable **Developer mode**, click **Load unpacked**, and select the **`Filecrypt-Decryptor/browser-extension`** folder (the folder containing `manifest.json`).

### Option 3: Standalone Windows Desktop CLI App (`.EXE`)
Prefer a standalone Windows executable that saves decrypted links directly to `<Container_Title>_<Host>.txt` files on disk?
- Check out the [**Filecrypt Decryptor Desktop CLI App (`v2.1.0`)**](../README.md) or download **`FilecryptDecryptor-x64.exe`** from the [**Latest CLI Release Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/latest).

---

## ⌨️ Controls & Settings

### Sticky Toolbar & Row Controls

| Control | Action | Description |
| :---: | :--- | :--- |
| **Mode Badge** | **Active Engine Status** | Displays `⚡ Instant CNL`, `⚡ Hybrid (2x)`, or `👻 Invisible (2x)` *(hover for full details)* |
| **`Settings`** | **Open Settings Popover** | Toggles the viewport-safe floating configuration menu (auto-closes on outside click, `Escape`, tab switch, or focus loss; syncs live across tabs) |
| **`★ Update vX.Y.Z`** | **View What's New** | *(Appears automatically when a new release is available)* Opens the in-page changelog modal and GitHub download link |
| **`📋 Copy Log`** | **Copy Debug Trace** | *(Visible when Debug Mode is ON)* Copies sanitized resolution logs to your clipboard |
| **`↻ Retry Failed`** | **Retry Failed Links** | *(Appears automatically if any links fail)* Re-queues all failed rows for resolution |
| **Host Dropdown** | **Select Target Scope** | Filter by `All Hosts`, individual host providers, or `CDN Pixeldrain` |
| **`⚡ Decrypt`** | **Decrypt Selected Scope** | Decrypts all links in the selected scope. When `✓ Decrypted`, **click & hold for 2s** to force manual re-decryption |
| **`📋 Copy Links`** | **Batch Copy URLs** | Copies all decrypted URLs for the currently selected host scope to your clipboard |
| **Row Click** | **Pin / Highlight Row** | Click anywhere on a table row to pin/highlight it with a gold left accent border |

### Configurable Settings (In-Page Popover & Toolbar Popup)

| Setting | Default | Description |
| :--- | :---: | :--- |
| **Concurrency (Max 4)** | **`2x (Default)`** | Number of parallel background workers (`1x Safe`, `2x Default`, `3x Fast`, `4x Max`) |
| **Auto-Decrypt on Select** | **`ON`** | Automatically starts decrypting a host as soon as you select it in the dropdown |
| **Instant CNL Decryption** | **`ON`** | Instantly decrypts AES-128-CBC Click'n'Load payloads in memory when available |
| **Skip Offline Links** | **`OFF`** | Skips rows marked with a red offline triangle icon during batch decryption |
| **Auto-Copy Host Links** | **`OFF`** | Automatically copies decrypted links to your clipboard as soon as a host finishes |
| **Check for Updates** | **`ON`** | Checks GitHub Releases (4-hour cache) and notifies you when a newer release is available |
| **Debug Logging Mode** | **`OFF`** | Prints detailed step-by-step resolution traces in the DevTools Console (`F12`) and enables the `📋 Copy Log` toolbar button |

> **Tip:** Whenever any setting differs from its default, click and hold **`↺ Restore Default Settings`** for **2 seconds** (available in both the in-page popover and the toolbar popup) to reset everything cleanly.

### Browser Toolbar Popup

| Tab | Controls & Info |
| :---: | :--- |
| **Home** | **Master Power Switch** (enable/disable across all Filecrypt tabs live), **Current Page Control** (pause/resume only the active container or Filecrypt tab), and **Active Profile** summary |
| **Settings** | Full two-way live-synced settings panel plus 2s hold-to-restore defaults |
| **About** | Installed version, update notification banner/dot, author info, and quick links to Repository, Issues, and Release Changelog |

---

## 📜 License

Copyright © 2026 **[ArvindSaini978](https://github.com/ArvindSaini978)**.  
This program is free software licensed under the **[GNU General Public License v3.0 (GPL-3.0)](https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE)**.