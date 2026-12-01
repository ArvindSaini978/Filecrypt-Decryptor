<div align="center">
  <img src="assets/icon.png" alt="Filecrypt Decryptor Icon" width="110" />
  <h1>Filecrypt Decryptor — Windows CLI App & Browser Extension</h1>
  <p>A high-performance, zero-overhead link decrypter and resolver for Filecrypt containers featuring native AES-128-CBC Instant Click'n'Load (CNL) decryption, a zero-flash in-memory resolver, ad/popup blocking, session persistence, selective link extraction, and SHA-256 verified auto-updates.</p>
  <p>
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/latest"><b>⬇ Download Standalone .EXE (v2.1.0)</b></a>
    &nbsp;•&nbsp;
    <a href="browser-extension/README.md"><b>🧩 Browser Extension (v1.0.0)</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/filecrypt_decryptor.go"><b>View Source Code</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE"><b>GPL-3.0 License</b></a>
    &nbsp;•&nbsp;
    <a href="https://github.com/ArvindSaini978/Filecrypt-Decryptor/issues"><b>Report Issue</b></a>
  </p>
</div>

---

> 💡 **Prefer decrypting directly inside your browser?** Check out the [**Filecrypt Decryptor Browser Extension (`v1.0.0`)**](browser-extension/README.md) for Chrome, Edge, and Brave (with in-page dark UI & screenshots)!

## 📸 Screenshots

<div align="center">
  <img alt="preview_1" src="assets/preview_1.png" />
  <hr/>
  <img alt="preview_2" src="assets/preview_2.png" />
  <hr/>
  <img alt="preview_3" src="assets/preview_3.png" />
</div>

---

## ✨ Key Features

- **⚡ Native AES-128-CBC Instant Click'n'Load (`⚡ CNL`):** Automatically extracts and decrypts Click'n'Load payloads locally in memory in **0.00s** (with zero button clicks or network hops), including smart host-domain matching and full support for **CNL-only containers** that have no table download buttons.
- **🔄 Zero-Flash In-Memory Resolver & Live Step 2/2 Progress:** When manual resolution is used, follows Filecrypt `/Link/` ➔ `/Go/` redirects directly in memory with **zero screen flashing**, live per-link spinner + progress bar, 10-link auto-pagination, and a balanced 8s/12s single-tab dark fallback for client-side hash hosts like `mega.nz`.
- **📋 Dedicated Extracted Links Viewer (`[V]`):** Inspect all cumulative decrypted URLs across hosts in a clean, paginated view (10 links/page) with **`[F]` Filter / View by Host**, **`[C]` Copy All / Shown Host URLs**, and **`[H]` Copy URLs by Host** without overflowing the console window.
- **🛠️ Dedicated Failed Links & Retry Manager (`[R]`):** Immediately detects dropped Wi-Fi/internet connections (`✗ Network Error`) without waiting for 20s timeouts, tracks `✗ Timeout (20s)` and `✗ Button Harvest` failures separately from valid links, and lets you retry all (`[A]`), specific numbers/ranges (`1, 3, 2-4`), or by host (`[H]`) while silently updating saved `.txt` files in exact episode order.
- **🎯 Selective Individual Link Decryption (`[L]`):** Browse all container links in a paginated table (25 links/page) and extract specific files or ranges (e.g., `1`, `1, 3, 5`, `2-6`, or `A`) with episode-aware filename truncation (`S01E04`, `Part.2`) and session-level link caching.
- **📦 SHA-256 Verified In-App Auto-Updater (`[U]`):** Checks GitHub Releases in the background on startup (with persistent `update_cache.json` caching), downloads the architecture-matched binary with a live progress bar, verifies its SHA-256 hash against the official `SHA256SUMS.txt`, and performs an atomic `.exe` hot-swap and restart.
- **🛡️ Multi-Layer Ad & Popup Blocker:** Automatically strips Filecrypt/CutCaptcha ad overlays, shadow-DOM click-jackers, and hijacked popup tabs at the protocol layer.
- **🔑 Captcha Session Persistence (`KEEP ALIVE`):** Keeps the browser session alive across multiple containers (`[N]`) so solved Captchas (`PHPSESSID`) stay remembered while the browser remains open.
- **⚙️ Structured Settings, Browser Detection & Self-Healing Config (`[S]`):** Categorized settings (`General`, `Behavior`, `Output`, `Session`) with real-time installed browser detection (`● Available` / `○ Unavailable` with automatic fallback), per-setting `[R] Reset to Default`, and silent `config.ini` auto-migration across app versions.
- **⌨️ Instant Single-Key Navigation & Banner Dismissal (`[D]`):** Trigger quick commands across Home, `[L]`, `[R]`, `[V]`, and Settings with a single keypress (with clipboard paste protection), dismiss all visible status/update banners at once via `[D]`, or cancel active operations anytime via `[Esc]` / `[X]`.

---

## ⚡ Go Native Engine Architecture

- **🚀 Pure Standalone Native Binary (~11.8 MB):** Compiled to a single, self-contained Windows executable (`x64`, `x86`, and `arm64`) with zero UPX packing that launches in **0.02s** with no `%TEMP%` unpacking delay.
- **🔌 Zero External Runtime Dependencies:** Communicates directly with your installed browser (Google Chrome, Microsoft Edge, Brave, or Chromium) over native Chrome DevTools Protocol (CDP) — no Python runtime or Node.js drivers required.
- **💾 Flexible `.txt` & Clipboard Output Modes:** Save decrypted URLs as `<Container_Title>_<Host>.txt` files per host, or disable disk saving (`Save URLs to .txt File: NO`) for a pure console + clipboard workflow.
- **📁 Clean `%APPDATA%` Isolation:** Stores `config.ini`, `update_cache.json`, and `browser_profile` inside `%APPDATA%\FilecryptDecryptor` so running the `.exe` from your Desktop or Downloads never litters profile folders next to the binary.

> *Note: The original Python implementation is archived in the [`legacy-python`](https://github.com/ArvindSaini978/Filecrypt-Decryptor/tree/legacy-python) branch.*

---

## 🚀 Quick Start

### Option 1: Standalone Windows Executable (Recommended)
1. Go to the [**Releases Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/latest) and download **`FilecryptDecryptor-x64.exe`** (or `-arm64.exe` / `-x86.exe` for your system).
2. Double-click the `.exe` to launch the app.
3. Paste any Filecrypt Container URL and press **Enter**!
> **Note:** Automatically detects installed **Google Chrome**, **Microsoft Edge**, **Brave Browser**, or **Chromium** on your PC. Press **`[S]` (Settings)** inside the app to switch browsers anytime.

### Option 2: Browser Extension (Chromium — Chrome, Edge, Brave)
Prefer decrypting links directly inside your browser with a dark glassmorphic toolbar?
- Check out the [**Filecrypt Decryptor Browser Extension (`v1.0.0`)**](browser-extension/README.md) documentation or download it from the [**`ext-v1.0.0` Release Page**](https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases/tag/ext-v1.0.0).

### Option 3: Run CLI App from Source Code
```powershell
git clone https://github.com/ArvindSaini978/Filecrypt-Decryptor.git
cd Filecrypt-Decryptor
go run filecrypt_decryptor.go
```

---

## ⌨️ In-App Controls & Shortcuts

| Key | Action | Description |
| :---: | :--- | :--- |
| **`[1-9]`** | **Decrypt Selected Host** | Extracts download links for a specific host provider |
| **`[A]`** | **Decrypt / Retry All** | Batch-extracts all hosts/links (`Host Selection` / `[L]`) or retries all failed links (`[R]`) |
| **`[L]`** | **Select Specific Links** | Browse all files (25/page) and decrypt specific links or ranges (e.g., `1, 3, 4-6`) |
| **`[V]`** | **View Extracted Links** | View all cumulative decrypted URLs (10/page) with `[F]` host filter & `[H]` copy by host |
| **`[R]`** | **View / Retry Failed Links** | Inspect and retry failed or offline links individually (`1, 3`), by host (`[H]`), or all (`[A]`) |
| **`[C]`** | **Copy Extracted URLs** | Copies decrypted or recovered URLs directly to Windows Clipboard |
| **`[N]`** | **New Container / Next Page** | Loads a new container URL on `Host Selection`, or flips to Next Page on `[L]` / `[V]` / `[R]` |
| **`[P]`** | **Previous Page** | Flips to Previous Page in paginated views (`[L]`, `[V]`, `[R]`) |
| **`[O]`** | **Open Output Folder** | Opens `./decrypted_links` in Windows Explorer to view saved `.txt` files |
| **`[S]`** | **Application Settings** | Customize Browser, Instant CNL, Resolve Mode, Updates, Save/Copy, and Debug Logs |
| **`[I]`** | **About & License** | View author info, repository link, GPL-3.0 license details, and manual update check (`[C]`) |
| **`[U]`** | **Update Application** | Opens the dedicated Update Page to auto-download, verify SHA-256, and install updates |
| **`[D]`** | **Dismiss Banner** | Clears all currently visible status, warning, or update notification banners on screen |
| **`[Esc]` / `[X]`** | **Cancel / Back** | Cancels container loading, Captcha waiting, or active decryption, or returns from submenus |
| **`[Q]`** | **Quit Application** | Cleanly closes the browser session and exits |

---

## 🛠️ Building the Standalone `.exe` Yourself

Ensure you have **Go 1.22+** installed:

### Option A: Automated Multi-Arch Build Script ([`build.ps1`](build.ps1))
Compiles `x64`, `x86`, and `arm64` executables and generates `dist\SHA256SUMS.txt` automatically (the exact script used to produce official GitHub Releases):
```powershell
go mod tidy
go install github.com/tc-hib/go-winres@latest
.\build.ps1
```

### Option B: Manual Single-Architecture Build
**1. Download Dependencies:**
```powershell
go mod tidy
```

**2. Embed Windows Icon & Metadata (`.syso`):**
```powershell
go install github.com/tc-hib/go-winres@latest
& "$env:USERPROFILE\go\bin\go-winres.exe" make --arch amd64
```
> **Architecture Note:** Use `--arch amd64` for standard 64-bit Windows (Intel/AMD), `--arch arm64` for Windows on ARM, `--arch 386` for 32-bit Windows, or `--arch amd64,386,arm64` to generate `.syso` resources for all architectures.

**3. Compile Standalone Executable:**
```powershell
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -trimpath -ldflags="-w" -o dist\FilecryptDecryptor-x64.exe
Remove-Item -Force rsrc_windows_*.syso -ErrorAction SilentlyContinue
```

---

## 📜 License

Copyright © 2026 **[ArvindSaini978](https://github.com/ArvindSaini978)**.  
This program is free software licensed under the **[GNU General Public License v3.0 (GPL-3.0)](https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE)**.