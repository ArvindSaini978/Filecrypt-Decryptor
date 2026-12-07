<div align="center">
  <img src="assets/icon.png" alt="Filecrypt Decryptor Icon" width="110" />
  <h1>Filecrypt Decryptor</h1>
  <p>Instantly decrypt and resolve Filecrypt containers with native AES-128-CBC Click'n'Load (CNL), silent background link resolution, and multi-layer ad/popup protection — available as a <b>Browser Extension (Chromium &amp; Firefox)</b> and a <b>Standalone Windows CLI App</b>.</p>
  <p>
    <a href="browser-extension/README.md"><b>🧩 Browser Extension Docs (v1.2.0)</b></a>
    &nbsp;•&nbsp;
    <a href="CLI_README.md"><b>🖥 Windows CLI Docs (v2.1.0)</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE"><b>GPL-3.0 License</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/issues"><b>Report Issue</b></a>
  </p>
</div>

---

## 🚀 Choose Your Edition

| | 🧩 Browser Extension (`v1.2.0`) *(Recommended)* | 🖥 Windows Desktop CLI (`v2.1.0`) |
| :--- | :--- | :--- |
| **Best For** | Everyday browsing right inside Filecrypt pages | Power users & batch `.txt` file export |
| **Platforms** | Windows, macOS, Linux *(Chrome, Edge, Brave, Opera, Vivaldi, Firefox)* | Windows (`x64`, `x86`, `arm64`) |
| **Interface** | In-page dark glassmorphic UI + 3-tab toolbar popup | Fast native Go terminal UI (`.EXE`) |
| **Decryption** | `0.00s` Instant CNL + `1x–4x` parallel zero-tab resolver + auto-retry | `0.00s` Instant CNL + zero-flash in-memory resolver + selective ranges |
| **Output** | Host-colored download buttons, batch/row copy, `CDN Pixeldrain` | Auto-saves `<Title>_<Host>.txt` files + Windows clipboard copy |
| **Controls & Updates** | Live Turn ON/OFF, Ad Shield toggle, Cloudflare recovery, What's New modal | `KEEP ALIVE` Captcha persistence, retry manager, SHA-256 auto-updater |
| **Documentation** | 👉 [**Read Extension Docs & Setup**](browser-extension/README.md) | 👉 [**Read Desktop CLI Docs & Setup**](CLI_README.md) |
| **Download** | [**⬇ Extension `.zip` / `.xpi` (`ext-v1.2.0`)**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.2.0) | [**⬇ Windows `.EXE` (`v2.1.0`)**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/v2.1.0) |

---

## 📸 Visual Previews

### 🧩 Browser Extension (`v1.2.0`)
<div align="center">
  <a href="browser-extension/README.md" title="Open Browser Extension Documentation">
    <img alt="Filecrypt Decryptor Browser Extension Preview" src="assets/ext_demo.webp" />
  </a>
  <p><i>👆 Click the preview above to open the full <a href="browser-extension/README.md"><b>Browser Extension Documentation &amp; Installation Guide</b></a>.</i></p>
</div>

<br/>

### 🖥 Windows Desktop CLI (`v2.1.0`)
<div align="center">
  <a href="CLI_README.md" title="Open Windows CLI App Documentation">
    <img alt="Filecrypt Decryptor Windows CLI Preview" src="assets/cli_preview_1.png" />
  </a>
  <p><i>👆 Click the preview above to open the full <a href="CLI_README.md"><b>Windows Desktop CLI Documentation &amp; Setup Guide</b></a>.</i></p>
</div>

---

## ⚡ Quick Install

### 🧩 Browser Extension (`v1.2.0`) — Chrome, Edge, Brave, Opera, Vivaldi & Firefox
- **Chrome, Edge, Brave, Opera & Vivaldi (`.zip`):**
  1. Download and extract **`FilecryptDecryptor-Extension-v1.2.0.zip`** from the [**`ext-v1.2.0` Release Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.2.0) into a permanent folder.
  2. Open your browser's Extensions page (`chrome://extensions/`, `edge://extensions/`, or `brave://extensions/`) and enable **Developer mode**.
  3. Click **Load unpacked** and select the extracted **`FilecryptDecryptor-Extension`** folder containing `manifest.json`. *(See [**Extension Docs**](browser-extension/README.md) for settings, controls & git install.)*
- **Mozilla Firefox (`.xpi` Signed Add-on):**
  1. Download **`FilecryptDecryptor-Extension-v1.2.0.xpi`** from the [**`ext-v1.2.0` Release Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.2.0).
  2. Drag and drop the `.xpi` file into Firefox (or install via `about:addons` ➔ ⚙️ ➔ **Install Add-on From File...**).
  *(See [**Extension Docs**](browser-extension/README.md) for settings, controls & git install.)*

### 🖥 Windows Desktop CLI (`v2.1.0`)
1. Download **`FilecryptDecryptor-x64.exe`** (or `-arm64.exe` / `-x86.exe`) from the [**Latest CLI Release**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/v2.1.0).
2. Double-click the `.exe`, paste any Filecrypt container URL, and press **Enter**. *(See [**Desktop CLI Docs**](CLI_README.md) for shortcuts & building from source.)*

---

## ✨ Shared Key Features

- **⚡ 0.00s Native AES-128-CBC Click'n'Load (`CNL`):** Decrypts Click'n'Load payloads locally in memory whenever available, with automatic fallback to silent link resolution.
- **👻 Silent Background Resolution:** Follows Filecrypt `/Link/` ➔ `/Go/` redirects cleanly without flashing tabs or hijacked popups.
- **🛡️ Multi-Layer Ad, Popup & Audio Protection:** Neutralizes Filecrypt/CutCaptcha trap links, background ad audio, shadow-DOM click-jackers, and unwanted popup windows.
- **🌐 Broad Domain Support:** Works across `filecrypt.cc`, `filecrypt.to`, `filecrypt.co`, `filecrypt.org`, and `filecrypt.is`.
- **🔒 Open Source & Privacy-First:** Zero third-party analytics, tracking, or telemetry — licensed under **GPL-3.0**.

---

## 📜 License

Copyright © 2026 **[ArvindSaini978](https://github.com/ArvindSaini978)**.  
This program is free software licensed under the **[GNU General Public License v3.0 (GPL-3.0)](https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE)**.