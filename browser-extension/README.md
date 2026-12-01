<div align="center">
  <img src="icon/icon_128.png" alt="Filecrypt Decryptor Icon" width="110" />
  <h1>Filecrypt Decryptor — Browser Extension v1.0.0</h1>
  <p>A high-performance, in-page link decryptor and parallel resolver for Filecrypt containers (Manifest V3) featuring native WebCrypto AES-128-CBC Instant Click'n'Load (CNL) decryption, a zero-tab parallel invisible resolver, multi-layer ad/popup blocking, and a modern dark glassmorphic UI.</p>
  <p>
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.0.0"><b>⬇ Download Browser Extension (v1.0.0)</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor"><b>🖥 View Standalone Desktop CLI App</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE"><b>GPL-3.0 License</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/issues"><b>Report Issue</b></a>
  </p>
</div>

---

## 📸 Preview & Screenshots

<div align="center">
  <img alt="Filecrypt Decryptor Extension Demo" src="../assets/ext_demo.webp" />
  <hr/>
  <img alt="Filecrypt Decryptor Hero Screenshot" src="../assets/ext_preview_1.png" />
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

## 🌐 Supported Browsers & Domains

- **Browsers (Chromium Manifest V3 — v102+):**
  - Google Chrome
  - Microsoft Edge
  - Brave Browser
  - Chromium / Opera / Vivaldi
- **Supported Filecrypt Domains:**
  - `filecrypt.cc` • `filecrypt.to` • `filecrypt.co` • `filecrypt.org` • `filecrypt.is`

---

## 🚀 Installation Guide (Developer Mode / Load Unpacked)

1. **Download or Clone the Extension:**
   - Download the extension `.zip` from the [**v1.0.0 Release Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.0.0) and extract it to a permanent folder on your PC, **or** clone the repository:
     ```powershell
     git clone https://github.com/ArvindSaini978/Filecrypt-Decryptor.git
     ```
2. **Open Your Browser's Extensions Page:**
   - **Chrome:** Navigate to `chrome://extensions/`
   - **Edge:** Navigate to `edge://extensions/`
   - **Brave:** Navigate to `brave://extensions/`
3. **Enable Developer Mode:**
   - Toggle on **Developer mode** (top-right corner in Chrome/Brave, or left sidebar in Edge).
4. **Load the Extension:**
   - Click **Load unpacked** and select the **`browser-extension`** folder (the folder containing `manifest.json`).
5. **Open Any Filecrypt Container:**
   - Visit any Filecrypt container URL, solve the Captcha if prompted, and the sticky **Filecrypt Decryptor** toolbar will initialize automatically!

---

## 🎛️ Toolbar Controls & Settings

### Sticky Toolbar Actions

| Control | Action | Description |
| :--- | :--- | :--- |
| **Mode Badge** | **Active Engine Status** | Displays `⚡ Mode: Instant CNL`, `⚡ Mode: Hybrid CNL + Invisible`, or `Mode: Invisible (2x Parallel)` |
| **`⚙️ Settings`** | **Settings Popover** | Opens the floating configuration menu (saved automatically via `chrome.storage.local`) |
| **`📋 Copy Log`** | **Copy Debug Trace** | *(Visible when Debug Mode is ON)* Copies sanitized resolution logs to your clipboard |
| **`↻ Retry Failed`** | **Retry Failed Links** | *(Appears automatically if any links fail)* Re-queues all failed rows for resolution |
| **Host Dropdown** | **Select Target Scope** | Switch between `All Hosts`, individual host mirrors, or `CDN Pixeldrain` |
| **`⚡ Decrypt`** | **Decrypt Selected Scope** | Decrypts all links for the selected host (or all hosts). When completed (`✓ Decrypted`), **click & hold for 1.8s** to force manual re-decryption |
| **`📋 Copy Links`** | **Batch Copy URLs** | Copies all decrypted URLs for the currently selected host scope to your clipboard |

### Configurable Settings (`⚙️ Settings`)

| Setting | Default | Description |
| :--- | :---: | :--- |
| **Concurrency (Max 4)** | **`2x (Default)`** | Number of parallel background workers (`1x Safe`, `2x Default`, `3x Fast`, `4x Max`) |
| **Auto-Decrypt on Select** | **`ON`** | Automatically starts decrypting a host as soon as you select it in the dropdown |
| **Instant CNL Decryption** | **`ON`** | Instantly decrypts AES-128-CBC Click'n'Load payloads in memory when available |
| **Skip Offline Links** | **`OFF`** | Skips rows marked with a red offline triangle icon during batch decryption |
| **Auto-Copy Host Links** | **`OFF`** | Automatically copies decrypted links to your clipboard as soon as a host finishes |
| **Debug Logging Mode** | **`OFF`** | Prints detailed step-by-step resolution traces in the DevTools Console (`F12`) and enables the `📋 Copy Log` toolbar button |

---

## 📁 Directory Structure

```text
browser-extension/
├── icon/
│   ├── icon_16.png
│   ├── icon_32.png
│   ├── icon_48.png
│   ├── icon_64.png
│   └── icon_128.png
├── background.js      # MV3 Service Worker: DNR header rules, ad blocking & parallel 302 capture
├── content.js         # In-page UI engine, WebCrypto AES-128 CNL decryptor & parallel worker queue
├── page-shield.js     # MAIN-world document_start popup blocker, timer freezer & shadow-DOM cleaner
├── manifest.json      # Chromium Manifest V3 configuration
└── README.md          # Browser Extension documentation
```

---

## 📜 License

Copyright © 2026 **[ArvindSaini978](https://github.com/ArvindSaini978)**.  
This program is free software licensed under the **[GNU General Public License v3.0 (GPL-3.0)](https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE)**.