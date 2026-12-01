<div align="center">
  <img src="icon/icon_128.png" alt="Filecrypt Decryptor Icon" width="110" />
  <h1>Filecrypt Decryptor — Browser Extension v1.0.0</h1>
  <p>A high-performance, in-page link decryptor and parallel resolver for Filecrypt containers (Manifest V3) featuring native WebCrypto AES-128-CBC Instant Click'n'Load (CNL) decryption, a zero-tab parallel invisible resolver, multi-layer ad/popup blocking, and a modern dark glassmorphic UI.</p>
  <p>
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.0.0"><b>⬇ Download Browser Extension (v1.0.0)</b></a>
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

- **⚡ Native WebCrypto AES-128-CBC Instant Click'n'Load (`⚡ Mode: Instant CNL`):** Automatically extracts and decrypts Click'n'Load payloads (`CNLPOP` and hidden CNL2 forms) directly in browser memory in **0.00s** using the native WebCrypto API, with smart host-domain matching and **Hybrid CNL + Invisible** support for multi-mirror containers.
- **🔄 Zero-Tab Parallel Invisible Resolver (`1x` – `4x` Concurrency):** Resolves Filecrypt `/Link/` ➔ `/Go/` redirects silently in the background without opening a single tab or flashing your screen, powered by dynamic `declarativeNetRequest` session rules, `webRequest` 302 Location header capture, and an off-screen sandboxed fallback.
- **🎨 Modern Dark UI Overhaul & Sticky Glassmorphic Toolbar:** Replaces Filecrypt's default interface with a sleek dark slate theme (`#0b0f17`), vibrant host-colored download buttons, episode group dividers (`S01E01`, `S01E02`), 60 FPS zero-reflow row hover/pinning, and crisp SVG online/offline status indicators.
- **🛡️ Multi-Layer Ad, Popup & Click-Jacker Shield:** Combines a `MAIN`-world `document_start` script (`page-shield.js`) with priority `declarativeNetRequest` block rules to neutralize `window.open` popups, shadow-DOM click-jackers, fake Captcha download buttons, and ad scripts before they load.
- **⏳ Floating Captcha Waiting Overlay:** Detects Filecrypt/CutCaptcha security checks, strips fake overlay links, and displays a non-intrusive bottom-right status card until you solve the Captcha and the container table loads.
- **🔁 Automatic & Manual Retry Engine + 1.8s Hold Force Re-Decrypt:** Automatically retries transient failures in background passes, provides a one-click **`↻ Retry Failed`** toolbar button, and lets you **click and hold `✓ Decrypted` for 1.8 seconds** (with a live indigo fill bar) to force a fresh manual re-decryption of any host.
- **🌐 Built-in `CDN Pixeldrain` Switcher & Batch Clipboard Copy:** Automatically adds a **`CDN Pixeldrain`** option in the host dropdown whenever Pixeldrain links are detected (rewriting `/u/` links to `cdn.pixeldrain.eu.cc`), alongside one-click batch copying (`📋 Copy Links`) and per-row `⚡ Decrypt` / `📋 Copy` buttons.
- **⚙️ Floating In-Page Settings Popover & Privacy-Safe Debug Logger:** Customize concurrency (`1x`–`4x`), Auto-Decrypt on Host Select, Instant CNL, Skip Offline Links, Auto-Copy, and Debug Logging directly from the sticky toolbar (`⚙️ Settings`) with persistent storage and a sanitized **`📋 Copy Log`** button.

---

## ⚡ Manifest V3 Engine Architecture

- **🚀 Pure Vanilla JavaScript (~108 KB, Zero Dependencies):** Built with 100% native browser APIs (`crypto.subtle`, `declarativeNetRequest`, `webRequest`, and `chrome.storage.local`) with zero third-party libraries or external network calls.
- **🔌 Dual-World Content Script Isolation:** Runs `page-shield.js` in the `MAIN` world at `document_start` to intercept `window.open` and freeze ad timers immediately, while `content.js` runs in an isolated world at `document_end` to manage the UI and parallel worker queue safely.
- **🛡️ Cloudflare Turnstile & Security Check Guard:** Scopes header modification rules strictly to `/Link/` and `/Go/` sub-frames so Cloudflare `/cdn-cgi/` verification challenges pass without interference.
- **🌐 Broad Chromium & Domain Compatibility:** Works on **Google Chrome**, **Microsoft Edge**, **Brave Browser**, **Chromium**, **Opera**, and **Vivaldi** (v102+) across `filecrypt.cc`, `filecrypt.to`, `filecrypt.co`, `filecrypt.org`, and `filecrypt.is`.

> *Note: Looking for the standalone Windows desktop app with `.txt` file saving? See the [**Go Native CLI App (`v2.1.0`)**](../README.md) in the root repository.*

---

## 🚀 Quick Start

### Option 1: Install from Release `.zip` (Recommended)
1. Go to the [**`ext-v1.0.0` Release Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.0.0) and download the extension `.zip` archive.
2. Extract the `.zip` archive to a permanent folder on your PC.
3. Open your browser's Extensions page (`chrome://extensions/`, `edge://extensions/`, or `brave://extensions/`).
4. Enable **Developer mode**, click **Load unpacked**, and select the extracted **`browser-extension`** folder (the folder containing `manifest.json`)!
> **Note:** Keep the extracted folder in a permanent location (such as `Documents` or `AppData`) so the browser can load it on startup.

### Option 2: Install from Source Code (Git Clone)
```powershell
git clone https://github.com/ArvindSaini978/Filecrypt-Decryptor.git
```
Then open `chrome://extensions/` (or `edge://extensions/` / `brave://extensions/`), enable **Developer mode**, click **Load unpacked**, and select the **`Filecrypt-Decryptor/browser-extension`** folder (the folder containing `manifest.json`).

### Option 3: Standalone Windows Desktop CLI App (`.EXE`)
Prefer a standalone Windows executable that saves decrypted links directly to `<Container_Title>_<Host>.txt` files on disk?
- Check out the [**Filecrypt Decryptor Desktop CLI App (`v2.1.0`)**](../README.md) or download **`FilecryptDecryptor-x64.exe`** from the [**Latest CLI Release Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/latest).

---

## ⌨️ In-Page Controls & Settings

### Option A: Sticky Toolbar & Row Controls

| Control | Action | Description |
| :---: | :--- | :--- |
| **Mode Badge** | **Active Engine Status** | Displays `⚡ Mode: Instant CNL`, `⚡ Mode: Hybrid CNL + Invisible`, or `Mode: Invisible (2x Parallel)` |
| **`⚙️ Settings`** | **Open Settings Menu** | Toggles the floating configuration popover (settings persist via `chrome.storage.local`) |
| **`📋 Copy Log`** | **Copy Debug Trace** | *(Visible when Debug Mode is ON)* Copies sanitized resolution logs to your clipboard |
| **`↻ Retry Failed`** | **Retry Failed Links** | *(Appears automatically if any links fail)* Re-queues all failed rows for resolution |
| **Host Dropdown** | **Select Target Scope** | Filter by `All Hosts`, individual host providers, or `CDN Pixeldrain` |
| **`⚡ Decrypt`** | **Decrypt Selected Scope** | Decrypts all links in the selected scope. When `✓ Decrypted`, **click & hold for 1.8s** to force manual re-decryption |
| **`📋 Copy Links`** | **Batch Copy URLs** | Copies all decrypted URLs for the currently selected host scope to your clipboard |
| **Row Click** | **Pin / Highlight Row** | Click anywhere on a table row to pin/highlight it with a gold left accent border |

### Option B: Configurable Settings (`⚙️ Settings`)

| Setting | Default | Description |
| :--- | :---: | :--- |
| **Concurrency (Max 4)** | **`2x (Default)`** | Number of parallel background workers (`1x Safe`, `2x Default`, `3x Fast`, `4x Max`) |
| **Auto-Decrypt on Select** | **`ON`** | Automatically starts decrypting a host as soon as you select it in the dropdown |
| **Instant CNL Decryption** | **`ON`** | Instantly decrypts AES-128-CBC Click'n'Load payloads in memory when available |
| **Skip Offline Links** | **`OFF`** | Skips rows marked with a red offline triangle icon during batch decryption |
| **Auto-Copy Host Links** | **`OFF`** | Automatically copies decrypted links to your clipboard as soon as a host finishes |
| **Debug Logging Mode** | **`OFF`** | Prints detailed step-by-step resolution traces in the DevTools Console (`F12`) and enables the `📋 Copy Log` toolbar button |

---

## 📜 License

Copyright © 2026 **[ArvindSaini978](https://github.com/ArvindSaini978)**.  
This program is free software licensed under the **[GNU General Public License v3.0 (GPL-3.0)](https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE)**.