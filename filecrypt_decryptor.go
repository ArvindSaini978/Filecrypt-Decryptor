// ==============================================================================
// Filecrypt Decryptor v2.1.0 (Go Native Engine)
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

package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"
	"unsafe"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/mattn/go-runewidth"
)

// ==============================================================================
// APPLICATION METADATA & UI WIDTH
// ==============================================================================

const (
	UIWidth             = 108
	AppTitle            = "FILECRYPT DECRYPTOR"
	AppVersion          = "v2.1.0"
	AppAuthor           = "ArvindSaini978"
	AppRepoURL          = "https://github.com/ArvindSaini978/Filecrypt-Decryptor"
	AppReleasesURL      = "https://github.com/ArvindSaini978/Filecrypt-Decryptor/releases"
	AppLatestReleaseAPI = "https://api.github.com/repos/ArvindSaini978/Filecrypt-Decryptor/releases/latest"
	AppGithubProfile    = "https://github.com/ArvindSaini978"
	AppLicense          = "GPL-3.0 License"
	AppLicenseURL       = "https://github.com/ArvindSaini978/Filecrypt-Decryptor/blob/master/LICENSE"
	AppYear             = "2026"
	AppDataFolder       = "FilecryptDecryptor"
	MaxSettingsSlots    = 19
	DefaultRequestDelay = 0.2
)

// ==============================================================================
// SOFT NORD / CATPPUCCIN MOCHA COLOR PALETTE (24-BIT TRUECOLOR ANSI)
// ==============================================================================

const (
	Reset          = "\x1b[0m"
	Bold           = "\x1b[1m"
	BorderSubtle   = "\x1b[38;2;59;66;82m"    // #3b4252
	BorderAccent   = "\x1b[38;2;94;129;172m"  // #5e81ac
	TextMain       = "\x1b[38;2;236;239;244m" // #eceff4
	TextMuted      = "\x1b[38;2;127;132;156m" // #7f849c
	AccentTeal     = "\x1b[38;2;136;192;208m" // #88c0d0
	AccentLavender = "\x1b[38;2;180;190;254m" // #b4befe
	AccentGreen    = "\x1b[38;2;163;190;140m" // #a3be8c
	AccentAmber    = "\x1b[38;2;235;203;139m" // #ebcb8b
	AccentCoral    = "\x1b[38;2;191;97;106m"  // #bf616a
	AccentMauve    = "\x1b[38;2;203;166;247m" // #cba6f7
)

var (
	AppDir     string // Directory where the executable resides (used for ./decrypted_links)
	AppDataDir string // %APPDATA%\FilecryptDecryptor (used for config.ini and browser_profile)
	ConfigPath string
	ansiRegex  = regexp.MustCompile(`\x1b\[[0-9;]*m`)

	ActiveSession          *SessionHolder
	ErrUserCancelled       = errors.New("cancelled by user")
	ErrBrowserClosed       = errors.New("browser or tab closed")
	ErrNetworkDisconnected = errors.New("network or internet disconnected")

	sharedHTTPTransport = &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: false},
		MaxIdleConns:        32,
		MaxIdleConnsPerHost: 16,
		IdleConnTimeout:     60 * time.Second,
	}

	BrowserPriorityOrder = []string{"chrome", "msedge", "brave", "chromium"}
)

// resolveSaveDir resolves save_directory relative to AppDir (next to the .exe) unless an
// absolute path was configured by the user.
func resolveSaveDir(cfg *AppConfig) string {
	raw := strings.TrimSpace(cfg.Get("Output", "save_directory", "./decrypted_links"))
	if raw == "" {
		raw = "./decrypted_links"
	}
	if filepath.IsAbs(raw) {
		if abs, err := filepath.Abs(raw); err == nil {
			return abs
		}
		return raw
	}
	if abs, err := filepath.Abs(filepath.Join(AppDir, raw)); err == nil {
		return abs
	}
	return filepath.Join(AppDir, raw)
}

// resolveProfileDir always returns %APPDATA%\FilecryptDecryptor\browser_profile.
func resolveProfileDir() string {
	target := filepath.Join(AppDataDir, "browser_profile")
	if abs, err := filepath.Abs(target); err == nil {
		return abs
	}
	return target
}

// ==============================================================================
// STRICT PER-BROWSER INSTALLATION DETECTION
// ==============================================================================

func findInstalledBrowserPath(choice string) string {
	choice = strings.ToLower(strings.TrimSpace(choice))

	// Collect all possible Program Files / AppData roots (including ProgramW6432 so 32-bit
	// processes on 64-bit Windows always see 64-bit C:\Program Files).
	roots := []string{
		os.Getenv("ProgramW6432"),
		os.Getenv("ProgramFiles"),
		os.Getenv("ProgramFiles(x86)"),
		os.Getenv("LocalAppData"),
		`C:\Program Files`,
		`C:\Program Files (x86)`,
	}

	var relPaths []string
	var exeNames []string

	switch choice {
	case "chrome":
		exeNames = []string{"chrome.exe"}
		relPaths = []string{`Google\Chrome\Application\chrome.exe`}
	case "msedge":
		exeNames = []string{"msedge.exe"}
		relPaths = []string{`Microsoft\Edge\Application\msedge.exe`}
	case "brave":
		exeNames = []string{"brave.exe"}
		relPaths = []string{`BraveSoftware\Brave-Browser\Application\brave.exe`}
	case "chromium":
		// "chromium" checks standalone Chromium first, then any installed Chromium-based
		// browser in order of availability (Chrome -> Edge -> Brave).
		exeNames = []string{"chromium.exe", "chrome.exe", "msedge.exe", "brave.exe"}
		relPaths = []string{
			`Chromium\Application\chrome.exe`,
			`Chromium\Application\chromium.exe`,
			`Google\Chrome\Application\chrome.exe`,
			`Microsoft\Edge\Application\msedge.exe`,
			`BraveSoftware\Brave-Browser\Application\brave.exe`,
		}
	default:
		return ""
	}

	for _, rel := range relPaths {
		for _, root := range roots {
			if root == "" {
				continue
			}
			full := filepath.Join(root, rel)
			if info, err := os.Stat(full); err == nil && !info.IsDir() {
				return full
			}
		}
	}

	for _, exeName := range exeNames {
		if p, err := exec.LookPath(exeName); err == nil && p != "" {
			return p
		}
	}
	return ""
}

func isBrowserInstalled(choice string) bool {
	return findInstalledBrowserPath(choice) != ""
}

func getFirstInstalledBrowser() string {
	for _, b := range BrowserPriorityOrder {
		if isBrowserInstalled(b) {
			return b
		}
	}
	return "chrome"
}

func getBrowserLabel(val string) string {
	val = strings.ToLower(strings.TrimSpace(val))
	if meta, ok := SettingsMetadata["1"]; ok {
		for _, opt := range meta.Options {
			if opt.Value == val {
				return opt.Label
			}
		}
	}
	switch val {
	case "chrome":
		return "Google Chrome"
	case "msedge":
		return "Microsoft Edge"
	case "brave":
		return "Brave Browser"
	case "chromium":
		return "Chromium"
	default:
		return strings.ToUpper(val)
	}
}

// ==============================================================================
// GITHUB RELEASES UPDATE CHECKER & SHA-256 VERIFIED AUTO-UPDATER
// ==============================================================================

type GitHubAsset struct {
	Name               string `json:"name"`
	Size               int64  `json:"size"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type GitHubReleaseResponse struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	HTMLURL     string        `json:"html_url"`
	PublishedAt string        `json:"published_at"`
	Assets      []GitHubAsset `json:"assets"`
}

type UpdateInfo struct {
	Checked         bool
	Available       bool
	LatestVersion   string
	ReleaseTitle    string
	ReleaseDate     string
	ReleasePageURL  string
	AssetName       string
	AssetURL        string
	AssetSize       int64
	ChecksumFileURL string
	LastError       string
}

var (
	updateMu           sync.RWMutex
	cachedUpdateInfo   UpdateInfo
	updateCheckRunning bool
)

func getExpectedReleaseAssetName() string {
	switch runtime.GOARCH {
	case "arm64":
		return "FilecryptDecryptor-arm64.exe"
	case "386":
		return "FilecryptDecryptor-x86.exe"
	default:
		return "FilecryptDecryptor-x64.exe"
	}
}

func parseSemverParts(v string) [3]int {
	var parts [3]int
	clean := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(v)), "v")
	if idx := strings.IndexAny(clean, "-+"); idx != -1 {
		clean = clean[:idx]
	}
	segs := strings.Split(clean, ".")
	for i := 0; i < 3 && i < len(segs); i++ {
		if n, err := strconv.Atoi(strings.TrimSpace(segs[i])); err == nil {
			parts[i] = n
		}
	}
	return parts
}

func isRemoteVersionNewer(localVer, remoteVer string) bool {
	l := parseSemverParts(localVer)
	r := parseSemverParts(remoteVer)
	for i := 0; i < 3; i++ {
		if r[i] > l[i] {
			return true
		}
		if r[i] < l[i] {
			return false
		}
	}
	return false
}

func cleanupOldExecutableArtifact() {
	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		return
	}
	_ = os.Remove(exePath + ".old")
	_ = os.Remove(exePath + ".tmp")
}

func checkGitHubForUpdates(timeout time.Duration) UpdateInfo {
	info := UpdateInfo{
		Checked:        true,
		ReleasePageURL: AppReleasesURL,
		AssetName:      getExpectedReleaseAssetName(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", AppLatestReleaseAPI, nil)
	if err != nil {
		info.LastError = err.Error()
		setUpdateInfo(info)
		return info
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", fmt.Sprintf("Filecrypt-Decryptor/%s", AppVersion))

	client := &http.Client{
		Timeout:   timeout,
		Transport: sharedHTTPTransport,
	}
	resp, err := client.Do(req)
	if err != nil {
		info.LastError = "Could not reach GitHub Releases API"
		setUpdateInfo(info)
		return info
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		info.LastError = fmt.Sprintf("GitHub API returned HTTP %d", resp.StatusCode)
		setUpdateInfo(info)
		return info
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		info.LastError = "Failed reading GitHub API response"
		setUpdateInfo(info)
		return info
	}

	var rel GitHubReleaseResponse
	if err := json.Unmarshal(bodyBytes, &rel); err != nil {
		info.LastError = "Invalid JSON from GitHub Releases API"
		setUpdateInfo(info)
		return info
	}

	tag := strings.TrimSpace(rel.TagName)
	if tag == "" {
		info.LastError = "No release tag found"
		setUpdateInfo(info)
		return info
	}

	info.LatestVersion = tag
	info.ReleaseTitle = strings.TrimSpace(rel.Name)
	if info.ReleaseTitle == "" {
		info.ReleaseTitle = AppTitle + " " + tag
	}
	if strings.TrimSpace(rel.HTMLURL) != "" {
		info.ReleasePageURL = strings.TrimSpace(rel.HTMLURL)
	}
	if len(rel.PublishedAt) >= 10 {
		info.ReleaseDate = rel.PublishedAt[:10]
	}

	expectedAsset := getExpectedReleaseAssetName()
	for _, a := range rel.Assets {
		nameLower := strings.ToLower(strings.TrimSpace(a.Name))
		if strings.EqualFold(a.Name, expectedAsset) {
			info.AssetName = a.Name
			info.AssetURL = a.BrowserDownloadURL
			info.AssetSize = a.Size
		} else if nameLower == "sha256sums.txt" {
			info.ChecksumFileURL = a.BrowserDownloadURL
		}
	}

	info.Available = isRemoteVersionNewer(AppVersion, tag)
	setUpdateInfo(info)
	return info
}

func getUpdateCachePath() string {
	return filepath.Join(AppDataDir, "update_cache.json")
}

func saveUpdateCacheToDisk(info UpdateInfo) {
	if AppDataDir == "" || info.LastError != "" || info.LatestVersion == "" {
		return
	}
	if data, err := json.MarshalIndent(info, "", "  "); err == nil {
		_ = os.WriteFile(getUpdateCachePath(), data, 0644)
	}
}

func loadUpdateCacheFromDisk(cfg *AppConfig) {
	if !cfg.GetBool("General", "check_for_updates", true) {
		return
	}
	raw, err := os.ReadFile(getUpdateCachePath())
	if err != nil {
		return
	}
	var cached UpdateInfo
	if err := json.Unmarshal(raw, &cached); err != nil || cached.LatestVersion == "" {
		return
	}
	cached.Available = isRemoteVersionNewer(AppVersion, cached.LatestVersion)
	cached.Checked = true
	cached.LastError = ""
	if !cached.Available {
		_ = os.Remove(getUpdateCachePath())
	}
	updateMu.Lock()
	cachedUpdateInfo = cached
	updateMu.Unlock()
}

func setUpdateInfo(info UpdateInfo) {
	updateMu.Lock()
	cachedUpdateInfo = info
	updateMu.Unlock()
	if info.Checked && info.LastError == "" && info.LatestVersion != "" {
		saveUpdateCacheToDisk(info)
	}
}

func getUpdateInfo() UpdateInfo {
	updateMu.RLock()
	defer updateMu.RUnlock()
	return cachedUpdateInfo
}

func startBackgroundUpdateCheckIfEnabled(cfg *AppConfig) {
	if !cfg.GetBool("General", "check_for_updates", true) {
		return
	}

	updateMu.Lock()
	if updateCheckRunning {
		updateMu.Unlock()
		return
	}
	updateCheckRunning = true
	updateMu.Unlock()

	go func() {
		defer func() {
			updateMu.Lock()
			updateCheckRunning = false
			updateMu.Unlock()
		}()

		res := checkGitHubForUpdates(3500 * time.Millisecond)
		for retry := 1; retry <= 2 && res.LastError != ""; retry++ {
			time.Sleep(3 * time.Second)
			res = checkGitHubForUpdates(5 * time.Second)
		}
	}()
}

func fetchExpectedSHA256FromSums(checksumURL, targetAssetName string) (string, error) {
	if checksumURL == "" {
		return "", errors.New("SHA256SUMS.txt asset was not found on the GitHub release")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", checksumURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", fmt.Sprintf("Filecrypt-Decryptor/%s", AppVersion))

	client := &http.Client{
		Timeout:   15 * time.Second,
		Transport: sharedHTTPTransport,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to download SHA256SUMS.txt: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("SHA256SUMS.txt returned HTTP %d", resp.StatusCode)
	}

	rawBytes, err := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	if err != nil {
		return "", err
	}

	lines := strings.Split(string(rawBytes), "\n")
	for _, rawLine := range lines {
		line := strings.TrimSpace(strings.TrimPrefix(rawLine, "\ufeff"))
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			hashCandidate := strings.ToLower(strings.TrimSpace(fields[0]))
			fileCandidate := strings.TrimLeft(strings.TrimSpace(fields[len(fields)-1]), "*./\\")
			if strings.EqualFold(fileCandidate, targetAssetName) && len(hashCandidate) == 64 {
				return hashCandidate, nil
			}
		}
	}

	return "", fmt.Errorf("hash for '%s' not found in SHA256SUMS.txt", targetAssetName)
}

func renderUpdateDownloadProgress(downloadedBytes, totalBytes int64, frameIdx int) {
	pct := int64(0)
	if totalBytes > 0 {
		pct = (downloadedBytes * 100) / totalBytes
		if pct > 100 {
			pct = 100
		}
	}
	barWidth := 34
	filled := 0
	if totalBytes > 0 {
		filled = int((downloadedBytes * int64(barWidth)) / totalBytes)
		if filled > barWidth {
			filled = barWidth
		}
	}

	spin := AccentTeal + spinnerFrames[frameIdx%len(spinnerFrames)] + Reset
	barColor := AccentTeal
	if totalBytes > 0 && downloadedBytes >= totalBytes {
		spin = AccentGreen + "✓" + Reset
		barColor = AccentGreen
	}

	bar := barColor + strings.Repeat("━", filled) + Reset + BorderSubtle + strings.Repeat("━", barWidth-filled) + Reset
	dlMB := float64(downloadedBytes) / (1024 * 1024)
	totMB := float64(totalBytes) / (1024 * 1024)
	if totalBytes > 0 {
		fmt.Printf("\r  %s  %sDownloading Update%s %s %s%3d%%%s %s(%.1f / %.1f MB)%s",
			spin, TextMain, Reset, bar, AccentTeal, pct, Reset, TextMuted, dlMB, totMB, Reset)
	} else {
		fmt.Printf("\r  %s  %sDownloading Update...%s %s(%.1f MB)%s",
			spin, TextMain, Reset, TextMuted, dlMB, Reset)
	}
}

func checkDirectoryWriteAccess(dir string) error {
	probeFile := filepath.Join(dir, fmt.Sprintf(".update_write_test_%d.tmp", os.Getpid()))
	f, err := os.OpenFile(probeFile, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return err
	}
	_ = f.Close()
	_ = os.Remove(probeFile)
	return nil
}

func performInAppUpdate(upInfo UpdateInfo) (bool, string) {
	if upInfo.AssetURL == "" {
		return false, "Direct executable asset was not found on this GitHub release. Please press [G] to download from GitHub."
	}

	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		return false, "Could not determine current executable path. Please press [G] to download from GitHub."
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil && resolved != "" {
		exePath = resolved
	}
	exeDir := filepath.Dir(exePath)

	// 1. Verify write permission in the executable's directory before downloading
	if err := checkDirectoryWriteAccess(exeDir); err != nil {
		return false, "No write access to the application folder (Protected Directory). Please press [G] to download from GitHub."
	}

	fmt.Printf("\n  %s⠋%s  %sFetching official SHA-256 checksum from SHA256SUMS.txt...%s\n",
		AccentTeal, Reset, TextMain, Reset)

	expectedHash, err := fetchExpectedSHA256FromSums(upInfo.ChecksumFileURL, upInfo.AssetName)
	if err != nil {
		return false, fmt.Sprintf("Could not verify SHA256SUMS.txt (%v). Please press [G] to download from GitHub.", err)
	}

	fmt.Printf("  %s✓%s  %sExpected SHA-256:%s %s%s%s\n\n",
		AccentGreen, Reset, TextMuted, Reset, AccentLavender, expectedHash, Reset)

	// 2. Download the new executable to .tmp while computing SHA-256 on the fly
	tmpPath := exePath + ".tmp"
	_ = os.Remove(tmpPath)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", upInfo.AssetURL, nil)
	if err != nil {
		return false, fmt.Sprintf("Failed creating download request: %v", err)
	}
	req.Header.Set("User-Agent", fmt.Sprintf("Filecrypt-Decryptor/%s", AppVersion))

	client := &http.Client{
		Transport: sharedHTTPTransport,
	}
	resp, err := client.Do(req)
	if err != nil {
		return false, fmt.Sprintf("Download failed (%v). Please press [G] to download from GitHub.", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Sprintf("Download server returned HTTP %d. Please press [G] to download from GitHub.", resp.StatusCode)
	}

	totalBytes := resp.ContentLength
	if totalBytes <= 0 {
		totalBytes = upInfo.AssetSize
	}

	outFile, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return false, "Cannot create update file in this directory (Permission Denied). Please press [G] to download from GitHub."
	}

	hasher := sha256.New()
	multiOut := io.MultiWriter(outFile, hasher)

	buf := make([]byte, 64*1024)
	var downloaded int64
	frame := 0
	renderUpdateDownloadProgress(0, totalBytes, 0)

	for {
		if checkCancelKeyPressed() {
			_ = outFile.Close()
			_ = os.Remove(tmpPath)
			fmt.Print("\n")
			return false, "Update download cancelled by user."
		}

		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, wErr := multiOut.Write(buf[:n]); wErr != nil {
				_ = outFile.Close()
				_ = os.Remove(tmpPath)
				fmt.Print("\n")
				return false, fmt.Sprintf("Disk write error during update: %v", wErr)
			}
			downloaded += int64(n)
			frame++
			renderUpdateDownloadProgress(downloaded, totalBytes, frame)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			_ = outFile.Close()
			_ = os.Remove(tmpPath)
			fmt.Print("\n")
			return false, fmt.Sprintf("Network error during download: %v", readErr)
		}
	}

	_ = outFile.Sync()
	_ = outFile.Close()
	renderUpdateDownloadProgress(totalBytes, totalBytes, frame)
	fmt.Print("\n\n")

	// 3. Verify SHA-256 hash matches SHA256SUMS.txt
	actualHash := strings.ToLower(hex.EncodeToString(hasher.Sum(nil)))
	if actualHash != expectedHash {
		_ = os.Remove(tmpPath)
		return false, fmt.Sprintf("SHA-256 checksum mismatch! (Expected %s..., got %s...). Aborted for your safety.",
			expectedHash[:12], actualHash[:12])
	}

	fmt.Printf("  %s✓%s  %sSHA-256 Checksum Verified:%s %s%s%s\n",
		AccentGreen, Reset, TextMain, Reset, AccentGreen, actualHash, Reset)

	// 4. Atomic swap on Windows: rename current running .exe -> .exe.old, then .exe.tmp -> .exe
	oldPath := exePath + ".old"
	_ = os.Remove(oldPath)

	if err := os.Rename(exePath, oldPath); err != nil {
		_ = os.Remove(tmpPath)
		return false, "Could not replace executable in this directory (Access Denied / Locked). Please press [G] to download from GitHub."
	}

	if err := os.Rename(tmpPath, exePath); err != nil {
		// Roll back if moving .tmp failed
		_ = os.Rename(oldPath, exePath)
		_ = os.Remove(tmpPath)
		return false, "Could not finalize updated executable in this directory. Please press [G] to download from GitHub."
	}

	return true, fmt.Sprintf("Successfully updated to %s & verified SHA-256 checksum!", upInfo.LatestVersion)
}

func restartIntoUpdatedBinary(session *SessionHolder) error {
	safeCloseBrowser(session)

	exePath, err := os.Executable()
	if err != nil || exePath == "" {
		return errors.New("could not locate updated executable path")
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil && resolved != "" {
		exePath = resolved
	}

	cmd := exec.Command(exePath, os.Args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = AppDir

	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Wait()
	os.Exit(0)
	return nil
}

// ==============================================================================
// WINDOWS NATIVE CONSOLE & MSVCRT FFI
// ==============================================================================

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procSetConsoleTitleW           = kernel32.NewProc("SetConsoleTitleW")
	procGetConsoleMode             = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode             = kernel32.NewProc("SetConsoleMode")
	procSetConsoleOutputCP         = kernel32.NewProc("SetConsoleOutputCP")
	procSetConsoleCP               = kernel32.NewProc("SetConsoleCP")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
	procSetConsoleScreenBufferSize = kernel32.NewProc("SetConsoleScreenBufferSize")
	procSetConsoleWindowInfo       = kernel32.NewProc("SetConsoleWindowInfo")
	msvcrt                         = syscall.NewLazyDLL("msvcrt.dll")
	procKbhit                      = msvcrt.NewProc("_kbhit")
	procGetwch                     = msvcrt.NewProc("_getwch")
)

type coord struct {
	X int16
	Y int16
}

type smallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

func packCoord(c coord) uintptr {
	return uintptr(uint32(uint16(c.X)) | (uint32(uint16(c.Y)) << 16))
}

func initWindowsConsole() {
	if runtime.GOOS != "windows" {
		return
	}
	procSetConsoleOutputCP.Call(65001)
	procSetConsoleCP.Call(65001)

	const enableVirtualTerminalProcessing = 0x0004
	for _, handleID := range []int{syscall.STD_OUTPUT_HANDLE, syscall.STD_ERROR_HANDLE} {
		h, err := syscall.GetStdHandle(handleID)
		if err == nil && h != syscall.InvalidHandle {
			var mode uint32
			procGetConsoleMode.Call(uintptr(h), uintptr(unsafe.Pointer(&mode)))
			procSetConsoleMode.Call(uintptr(h), uintptr(mode|enableVirtualTerminalProcessing))
		}
	}

	hOut, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err == nil && hOut != syscall.InvalidHandle {
		var info consoleScreenBufferInfo
		ret, _, _ := procGetConsoleScreenBufferInfo.Call(uintptr(hOut), uintptr(unsafe.Pointer(&info)))
		if ret != 0 {
			width := int(info.Window.Right - info.Window.Left + 1)
			targetCols := int16(UIWidth + 6)
			targetLines := int16(44)
			if width < UIWidth+2 {
				newBufSize := info.Size
				if newBufSize.X < targetCols {
					newBufSize.X = targetCols
				}
				if newBufSize.Y < targetLines {
					newBufSize.Y = 3000
				}
				procSetConsoleScreenBufferSize.Call(uintptr(hOut), packCoord(newBufSize))
				rect := smallRect{
					Left:   0,
					Top:    0,
					Right:  targetCols - 1,
					Bottom: targetLines - 1,
				}
				procSetConsoleWindowInfo.Call(uintptr(hOut), 1, uintptr(unsafe.Pointer(&rect)))
			}
		}
	}
}

func setWindowTitle(subtitle string) {
	fullTitle := fmt.Sprintf("Filecrypt Decryptor %s", AppVersion)
	if subtitle != "" {
		fullTitle = fmt.Sprintf("%s  —  %s", fullTitle, subtitle)
	}
	if runtime.GOOS == "windows" {
		ptr, err := syscall.UTF16PtrFromString(fullTitle)
		if err == nil {
			procSetConsoleTitleW.Call(uintptr(unsafe.Pointer(ptr)))
		}
	} else {
		fmt.Printf("\033]0;%s\007", fullTitle)
	}
}

func clearScreen() {
	fmt.Print("\x1b[2J\x1b[3J\x1b[H")
}

func kbhit() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	ret, _, _ := procKbhit.Call()
	return ret != 0
}

func getwch() rune {
	if runtime.GOOS != "windows" {
		return 0
	}
	ret, _, _ := procGetwch.Call()
	return rune(ret)
}

func drainKeyboardBuffer() {
	if runtime.GOOS != "windows" {
		return
	}
	for kbhit() {
		ch := getwch()
		if (ch == 0x00 || ch == 0xe0) && kbhit() {
			getwch()
		}
	}
}

func printGoodbyeMessage() {
	fmt.Printf("\n  %s◆%s %sThank you for using %s%s %s%s %s— Goodbye!%s\n\n",
		Bold+AccentTeal, Reset,
		TextMuted,
		Bold+TextMain, AppTitle, AppVersion, Reset,
		AccentTeal, Reset)
	time.Sleep(750 * time.Millisecond)
}

func exitCleanly() {
	safeCloseBrowser(ActiveSession)
	cleanupOldExecutableArtifact()
	printGoodbyeMessage()
	os.Exit(0)
}

func checkCancelKeyPressed() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	for kbhit() {
		ch := getwch()
		if ch == 0x03 {
			exitCleanly()
		}
		if ch == 0x00 || ch == 0xe0 {
			if kbhit() {
				getwch()
			}
			continue
		}
		if ch == 0x1b || ch == 'x' || ch == 'X' {
			return true
		}
	}
	return false
}

func printCancelTip(destination string) {
	fmt.Printf("  %sTip: Press%s %s[Esc]%s %sor%s %s[X]%s %sat any time to cancel and return to %s.%s\n\n",
		TextMuted, Reset,
		Bold+AccentAmber, Reset,
		TextMuted, Reset,
		Bold+AccentAmber, Reset,
		TextMuted, destination, Reset)
}

// ==============================================================================
// TRUECOLOR ANSI TEXT & RICH-ACCURATE BOX / TABLE LAYOUT ENGINE
// ==============================================================================

func stripANSI(s string) string {
	return ansiRegex.ReplaceAllString(s, "")
}

func visibleWidth(s string) int {
	return runewidth.StringWidth(stripANSI(s))
}

func padRight(s string, width int) string {
	w := visibleWidth(s)
	if w >= width {
		return s
	}
	return s + strings.Repeat(" ", width-w)
}

func padLeft(s string, width int) string {
	w := visibleWidth(s)
	if w >= width {
		return s
	}
	return strings.Repeat(" ", width-w) + s
}

func padCenter(s string, width int) string {
	w := visibleWidth(s)
	if w >= width {
		return s
	}
	left := (width - w) / 2
	right := width - w - left
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", right)
}

func decodeRuneInString(s string) (rune, int) {
	for _, r := range s {
		return r, len(string(r))
	}
	return 0, 0
}

type styledRune struct {
	r     rune
	style string
	width int
}

func parseStyledRunes(s string) []styledRune {
	var res []styledRune
	curStyle := ""
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' {
			start := i
			i++
			for i < len(s) {
				ch := s[i]
				i++
				if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
					break
				}
			}
			escSeq := s[start:i]
			if escSeq == Reset {
				curStyle = ""
			} else {
				curStyle += escSeq
			}
			continue
		}
		r, size := decodeRuneInString(s[i:])
		res = append(res, styledRune{
			r:     r,
			style: curStyle,
			width: runewidth.RuneWidth(r),
		})
		i += size
	}
	return res
}

func renderStyledRunes(chars []styledRune) string {
	if len(chars) == 0 {
		return ""
	}
	var sb strings.Builder
	curStyle := ""
	for _, c := range chars {
		if c.style != curStyle {
			sb.WriteString(Reset)
			sb.WriteString(c.style)
			curStyle = c.style
		}
		sb.WriteRune(c.r)
	}
	if curStyle != "" {
		sb.WriteString(Reset)
	}
	return sb.String()
}

func truncateWithEllipsis(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if visibleWidth(s) <= maxWidth {
		return s
	}
	if maxWidth <= 1 {
		return "…"
	}
	chars := parseStyledRunes(s)
	curW := 0
	endIdx := 0
	for endIdx < len(chars) {
		if curW+chars[endIdx].width > maxWidth-1 {
			break
		}
		curW += chars[endIdx].width
		endIdx++
	}
	return renderStyledRunes(chars[:endIdx]) + Reset + TextMuted + "…" + Reset
}

var episodeTokenRegex = regexp.MustCompile(`(?i)(?:^|[._\-\s\[])(S\d{1,2}E\d{1,3}|E\d{1,3}|EP\.?\d{1,3}|Part\.?\d{1,3}|Pt\.?\d{1,3})(?:$|[._\-\s\]])`)

func truncateMiddlePlain(s string, maxWidth int, mainStyle string) string {
	if maxWidth <= 0 {
		return ""
	}
	if runewidth.StringWidth(s) <= maxWidth {
		return mainStyle + s + Reset
	}
	if maxWidth <= 5 {
		return mainStyle + runewidth.Truncate(s, maxWidth, "…") + Reset
	}

	tailLen := (maxWidth - 1) / 3
	if tailLen < 12 && maxWidth > 26 {
		tailLen = 12
	}
	headLen := maxWidth - 1 - tailLen

	if subLoc := episodeTokenRegex.FindStringSubmatchIndex(s); len(subLoc) >= 4 {
		epStart, epEnd := subLoc[2], subLoc[3]
		epEndWidth := runewidth.StringWidth(s[:epEnd])
		if epEndWidth > headLen {
			epToken := s[epStart:epEnd]
			epW := runewidth.StringWidth(epToken)
			if epW+6 < headLen {
				prefixBudget := headLen - epW - 1
				runes := []rune(s[:epStart])
				pEnd := 0
				pw := 0
				for i, r := range runes {
					rw := runewidth.RuneWidth(r)
					if pw+rw > prefixBudget {
						break
					}
					pw += rw
					pEnd = i + 1
				}

				allRunes := []rune(s)
				tailStart := len(allRunes)
				tw := 0
				for i := len(allRunes) - 1; i >= 0; i-- {
					rw := runewidth.RuneWidth(allRunes[i])
					if tw+rw > tailLen {
						break
					}
					tw += rw
					tailStart = i
				}

				return mainStyle + string(runes[:pEnd]) + Reset + TextMuted + "…" + Reset +
					Bold + AccentTeal + epToken + Reset +
					TextMuted + "…" + Reset + mainStyle + string(allRunes[tailStart:]) + Reset
			}
		}
	}

	runes := []rune(s)
	headEnd := 0
	hw := 0
	for i, r := range runes {
		rw := runewidth.RuneWidth(r)
		if hw+rw > headLen {
			break
		}
		hw += rw
		headEnd = i + 1
	}

	tailStart := len(runes)
	tw := 0
	for i := len(runes) - 1; i >= headEnd; i-- {
		rw := runewidth.RuneWidth(runes[i])
		if tw+rw > tailLen {
			break
		}
		tw += rw
		tailStart = i
	}

	return mainStyle + string(runes[:headEnd]) + Reset + TextMuted + "…" + Reset + mainStyle + string(runes[tailStart:]) + Reset
}

func wrapSingleStyledLine(line string, maxWidth int) []string {
	if maxWidth <= 0 {
		return []string{""}
	}
	if visibleWidth(line) <= maxWidth {
		return []string{line}
	}

	chars := parseStyledRunes(line)
	if len(chars) == 0 {
		return []string{""}
	}

	var out []string
	idx := 0
	n := len(chars)

	for idx < n {
		if len(out) > 0 {
			for idx < n && chars[idx].r == ' ' {
				idx++
			}
			if idx >= n {
				break
			}
		}

		curW := 0
		endIdx := idx
		lastSpaceIdx := -1

		for endIdx < n {
			w := chars[endIdx].width
			if curW+w > maxWidth {
				break
			}
			if chars[endIdx].r == ' ' {
				lastSpaceIdx = endIdx
			}
			curW += w
			endIdx++
		}

		if endIdx == n {
			out = append(out, renderStyledRunes(chars[idx:n]))
			break
		}

		if lastSpaceIdx > idx {
			out = append(out, renderStyledRunes(chars[idx:lastSpaceIdx]))
			idx = lastSpaceIdx + 1
		} else {
			if endIdx == idx {
				endIdx = idx + 1
			}
			out = append(out, renderStyledRunes(chars[idx:endIdx]))
			idx = endIdx
		}
	}

	if len(out) == 0 {
		return []string{""}
	}
	return out
}

func wrapStyledText(text string, maxWidth int) []string {
	rawLines := strings.Split(text, "\n")
	var out []string
	for _, line := range rawLines {
		wrapped := wrapSingleStyledLine(line, maxWidth)
		out = append(out, wrapped...)
	}
	return out
}

func renderPanel(lines []string, title string, borderColor string, padY int, padX int) string {
	innerWidth := UIWidth - 2
	contentWidth := innerWidth - (padX * 2)
	padXStr := strings.Repeat(" ", padX)

	var sb strings.Builder

	if title == "" {
		sb.WriteString(borderColor)
		sb.WriteString("╭")
		sb.WriteString(strings.Repeat("─", innerWidth))
		sb.WriteString("╮")
		sb.WriteString(Reset)
		sb.WriteString("\n")
	} else {
		titleSegmented := " " + title + " "
		tWidth := visibleWidth(titleSegmented)
		rem := innerWidth - 1 - tWidth
		if rem < 1 {
			rem = 1
		}
		sb.WriteString(borderColor)
		sb.WriteString("╭─")
		sb.WriteString(Reset)
		sb.WriteString(titleSegmented)
		sb.WriteString(borderColor)
		sb.WriteString(strings.Repeat("─", rem))
		sb.WriteString("╮")
		sb.WriteString(Reset)
		sb.WriteString("\n")
	}

	emptyLine := borderColor + "│" + Reset + strings.Repeat(" ", innerWidth) + borderColor + "│" + Reset + "\n"
	for i := 0; i < padY; i++ {
		sb.WriteString(emptyLine)
	}

	for _, rawLine := range lines {
		for _, l := range wrapStyledText(rawLine, contentWidth) {
			padded := padRight(l, contentWidth)
			sb.WriteString(borderColor)
			sb.WriteString("│")
			sb.WriteString(Reset)
			sb.WriteString(padXStr)
			sb.WriteString(padded)
			sb.WriteString(padXStr)
			sb.WriteString(borderColor)
			sb.WriteString("│")
			sb.WriteString(Reset)
			sb.WriteString("\n")
		}
	}

	for i := 0; i < padY; i++ {
		sb.WriteString(emptyLine)
	}

	sb.WriteString(borderColor)
	sb.WriteString("╰")
	sb.WriteString(strings.Repeat("─", innerWidth))
	sb.WriteString("╯")
	sb.WriteString(Reset)
	return sb.String()
}

func printPanel(lines []string, title string, borderColor string, padY int, padX int) {
	fmt.Println(renderPanel(lines, title, borderColor, padY, padX))
}

func renderDismissiblePanel(lines []string, title string, borderColor string, padY int, padX int) string {
	innerWidth := UIWidth - 2
	contentWidth := innerWidth - (padX * 2)
	padXStr := strings.Repeat(" ", padX)

	rightBadge := " " + Bold + borderColor + "[D] Dismiss" + Reset + " "
	rightBadgeW := visibleWidth(rightBadge)

	var sb strings.Builder

	if title == "" {
		rem := innerWidth - 1 - rightBadgeW
		if rem < 1 {
			rem = 1
		}
		sb.WriteString(borderColor)
		sb.WriteString("╭")
		sb.WriteString(strings.Repeat("─", rem))
		sb.WriteString(Reset)
		sb.WriteString(rightBadge)
		sb.WriteString(borderColor)
		sb.WriteString("─╮")
		sb.WriteString(Reset)
		sb.WriteString("\n")
	} else {
		titleSegmented := " " + title + " "
		tWidth := visibleWidth(titleSegmented)
		rem := innerWidth - 2 - tWidth - rightBadgeW
		if rem < 1 {
			rem = 1
		}
		sb.WriteString(borderColor)
		sb.WriteString("╭─")
		sb.WriteString(Reset)
		sb.WriteString(titleSegmented)
		sb.WriteString(borderColor)
		sb.WriteString(strings.Repeat("─", rem))
		sb.WriteString(Reset)
		sb.WriteString(rightBadge)
		sb.WriteString(borderColor)
		sb.WriteString("─╮")
		sb.WriteString(Reset)
		sb.WriteString("\n")
	}

	emptyLine := borderColor + "│" + Reset + strings.Repeat(" ", innerWidth) + borderColor + "│" + Reset + "\n"
	for i := 0; i < padY; i++ {
		sb.WriteString(emptyLine)
	}

	for _, rawLine := range lines {
		for _, l := range wrapStyledText(rawLine, contentWidth) {
			padded := padRight(l, contentWidth)
			sb.WriteString(borderColor)
			sb.WriteString("│")
			sb.WriteString(Reset)
			sb.WriteString(padXStr)
			sb.WriteString(padded)
			sb.WriteString(padXStr)
			sb.WriteString(borderColor)
			sb.WriteString("│")
			sb.WriteString(Reset)
			sb.WriteString("\n")
		}
	}

	for i := 0; i < padY; i++ {
		sb.WriteString(emptyLine)
	}

	sb.WriteString(borderColor)
	sb.WriteString("╰")
	sb.WriteString(strings.Repeat("─", innerWidth))
	sb.WriteString("╯")
	sb.WriteString(Reset)
	return sb.String()
}

func printDismissiblePanel(lines []string, title string, borderColor string, padY int, padX int) {
	fmt.Println(renderDismissiblePanel(lines, title, borderColor, padY, padX))
}

type tableCol struct {
	Header  string
	Width   int
	Justify string
	NoWrap  bool
}

type tableRow struct {
	IsSection    bool
	SectionTitle string
	Cells        []string
}

func formatRuleLine(ruleChar string, title string, totalWidth int) string {
	if title == "" {
		return BorderSubtle + strings.Repeat(ruleChar, totalWidth) + Reset
	}
	titleSegmented := " " + title + " "
	tWidth := visibleWidth(titleSegmented)
	rem := totalWidth - 2 - tWidth
	if rem < 1 {
		rem = 1
	}
	return BorderSubtle + strings.Repeat(ruleChar, 2) + Reset +
		titleSegmented +
		BorderSubtle + strings.Repeat(ruleChar, rem) + Reset
}

func renderTable(cols []tableCol, rows []tableRow, heavyHeader bool, totalInnerWidth int) []string {
	numCols := len(cols)
	overhead := (3 * numCols) - 1
	availContentWidth := totalInnerWidth - overhead

	fixedSum := 0
	flexCount := 0
	for _, c := range cols {
		if c.Width > 0 {
			fixedSum += c.Width
		} else {
			flexCount++
		}
	}

	availForFlex := availContentWidth - fixedSum
	flexColWidth := 10
	if flexCount > 0 && availForFlex > flexCount*4 {
		flexColWidth = availForFlex / flexCount
	}

	colWidths := make([]int, numCols)
	usedContent := 0
	for i, c := range cols {
		if c.Width > 0 {
			colWidths[i] = c.Width
		} else {
			colWidths[i] = flexColWidth
		}
		usedContent += colWidths[i]
	}
	if usedContent < availContentWidth {
		diff := availContentWidth - usedContent
		added := false
		for i, c := range cols {
			if c.Width == 0 {
				colWidths[i] += diff
				added = true
				break
			}
		}
		if !added && numCols > 0 {
			colWidths[numCols-1] += diff
		}
	}

	formatCellLine := func(text string, w int, justify string) string {
		switch justify {
		case "center":
			return padCenter(text, w)
		case "right":
			return padLeft(text, w)
		default:
			return padRight(text, w)
		}
	}

	var out []string
	out = append(out, "")

	var hdrBuilder strings.Builder
	for i, c := range cols {
		if i > 0 {
			hdrBuilder.WriteString(" ")
		}
		cellText := Bold + TextMuted + c.Header + Reset
		hdrBuilder.WriteString(" ")
		hdrBuilder.WriteString(formatCellLine(cellText, colWidths[i], c.Justify))
		hdrBuilder.WriteString(" ")
	}
	out = append(out, hdrBuilder.String())

	ruleChar := "─"
	if heavyHeader {
		ruleChar = "━"
	}

	// Merge the first section title ("General") directly into the header underline
	startRowIdx := 0
	headerSectionTitle := ""
	if len(rows) > 0 && rows[0].IsSection {
		headerSectionTitle = rows[0].SectionTitle
		startRowIdx = 1
	}
	out = append(out, formatRuleLine(ruleChar, headerSectionTitle, totalInnerWidth))

	spannedCol1Boost := 0
	if numCols >= 3 && cols[1].Justify == "left" && cols[1].NoWrap {
		for idx := startRowIdx; idx < len(rows); idx++ {
			r := rows[idx]
			if r.IsSection {
				continue
			}
			lastVal := ""
			if numCols-1 < len(r.Cells) {
				lastVal = r.Cells[numCols-1]
			}
			if lastVal == "" && len(r.Cells) > 1 {
				w := visibleWidth(r.Cells[1])
				if w-colWidths[1] > spannedCol1Boost {
					spannedCol1Boost = w - colWidths[1]
				}
			}
		}
		if spannedCol1Boost > 8 {
			spannedCol1Boost = 8
		}
	}

	for idx := startRowIdx; idx < len(rows); idx++ {
		r := rows[idx]
		if r.IsSection {
			out = append(out, formatRuleLine("─", r.SectionTitle, totalInnerWidth))
			continue
		}

		rowColWidths := make([]int, numCols)
		copy(rowColWidths, colWidths)
		activeCols := numCols

		lastNonEmpty := -1
		for i := numCols - 1; i >= 0; i-- {
			val := ""
			if i < len(r.Cells) {
				val = r.Cells[i]
			}
			if val != "" {
				lastNonEmpty = i
				break
			}
		}
		if lastNonEmpty >= 0 && lastNonEmpty < numCols-1 &&
			cols[lastNonEmpty].Justify == "left" && cols[lastNonEmpty].NoWrap {
			extraWidth := 0
			for i := lastNonEmpty + 1; i < numCols; i++ {
				extraWidth += 3 + rowColWidths[i]
			}
			rowColWidths[lastNonEmpty] += extraWidth
			activeCols = lastNonEmpty + 1

			if lastNonEmpty >= 2 && spannedCol1Boost > 0 && rowColWidths[lastNonEmpty]-spannedCol1Boost >= 20 {
				rowColWidths[1] += spannedCol1Boost
				rowColWidths[lastNonEmpty] -= spannedCol1Boost
			}
		}

		wrappedCells := make([][]string, activeCols)
		maxLines := 1
		for i := 0; i < activeCols; i++ {
			val := ""
			if i < len(r.Cells) {
				val = r.Cells[i]
			}
			var linesForCell []string
			if cols[i].NoWrap {
				linesForCell = []string{truncateWithEllipsis(val, rowColWidths[i])}
			} else {
				linesForCell = wrapStyledText(val, rowColWidths[i])
			}
			if len(linesForCell) == 0 {
				linesForCell = []string{""}
			}
			wrappedCells[i] = linesForCell
			if len(linesForCell) > maxLines {
				maxLines = len(linesForCell)
			}
		}

		for lineIdx := 0; lineIdx < maxLines; lineIdx++ {
			var rowBuilder strings.Builder
			for colIdx := 0; colIdx < activeCols; colIdx++ {
				if colIdx > 0 {
					rowBuilder.WriteString(" ")
				}
				cellLine := ""
				if lineIdx < len(wrappedCells[colIdx]) {
					cellLine = wrappedCells[colIdx][lineIdx]
				}
				rowBuilder.WriteString(" ")
				rowBuilder.WriteString(formatCellLine(cellLine, rowColWidths[colIdx], cols[colIdx].Justify))
				rowBuilder.WriteString(" ")
			}
			out = append(out, rowBuilder.String())
		}
	}

	out = append(out, "")
	return out
}

// ==============================================================================
// HEADER, PREVIEW, AND INFO PANELS
// ==============================================================================

func printAppHeader(breadcrumbPath string, clear bool, windowSubtitle string) {
	if clear {
		clearScreen()
	}

	rawParts := strings.Split(breadcrumbPath, "/")
	var parts []string
	for _, p := range rawParts {
		parts = append(parts, strings.TrimSpace(p))
	}

	if windowSubtitle != "" {
		setWindowTitle(windowSubtitle)
	} else {
		subParts := parts
		if len(parts) > 1 {
			subParts = parts[1:]
		}
		setWindowTitle(strings.Join(subParts, " › "))
	}

	var coloredParts []string
	for i, part := range parts {
		if i == len(parts)-1 {
			coloredParts = append(coloredParts, Bold+AccentLavender+part+Reset)
		} else {
			coloredParts = append(coloredParts, TextMuted+part+Reset)
		}
	}
	crumbStr := strings.Join(coloredParts, " "+TextMuted+"›"+Reset+" ")

	innerContentWidth := UIWidth - 6

	upInfo := getUpdateInfo()
	updateBadge := ""
	if upInfo.Available && upInfo.LatestVersion != "" {
		updateBadge = "   " + Bold + AccentAmber + "★ Update Available: " + upInfo.LatestVersion + Reset
	}

	titleLine := Bold + AccentTeal + "◆   " + AppTitle + Reset + "  " +
		Bold + AccentLavender + AppVersion + Reset +
		updateBadge + "   " +
		Bold + AccentTeal + "◆" + Reset
	centeredTitle := padCenter(titleLine, innerContentWidth)

	ruleLine := BorderSubtle + strings.Repeat("─", innerContentWidth) + Reset

	locationLine := TextMuted + "Location:" + Reset + " " + crumbStr
	metaBadge := ""
	if len(breadcrumbPath) < 35 {
		metaBadge = TextMuted + "by" + Reset + " " + AccentTeal + AppAuthor + Reset + " " +
			BorderSubtle + "│" + Reset + " " + TextMuted + AppLicense + Reset
	}

	locWidth := visibleWidth(locationLine)
	metaWidth := visibleWidth(metaBadge)
	spaceBetween := innerContentWidth - locWidth - metaWidth
	if spaceBetween < 1 {
		spaceBetween = 1
	}
	bottomRow := locationLine + strings.Repeat(" ", spaceBetween) + metaBadge

	printPanel([]string{centeredTitle, ruleLine, bottomRow}, "", BorderAccent, 0, 2)
}

func renderUpdateNotificationBanner(upInfo UpdateInfo) {
	if !upInfo.Available {
		return
	}
	innerContentWidth := UIWidth - 6
	leftMsg := Bold + AccentAmber + "★ New Update Available: " + Reset +
		Bold + AccentGreen + upInfo.LatestVersion + Reset + " " +
		TextMuted + "(Current: " + AppVersion + ")" + Reset
	rightMsg := TextMuted + "Press " + Reset + Bold + AccentTeal + "[U]" + Reset +
		TextMain + " for Update Details & Auto-Install" + Reset

	spaceBetween := innerContentWidth - visibleWidth(leftMsg) - visibleWidth(rightMsg)
	var line string
	if spaceBetween >= 3 {
		line = leftMsg + strings.Repeat(" ", spaceBetween) + rightMsg
	} else {
		line = leftMsg + "  " + BorderSubtle + "│" + Reset + "  " + rightMsg
	}
	title := Bold + AccentAmber + "Update Notification" + Reset
	printDismissiblePanel([]string{line}, title, AccentAmber, 0, 2)
}

func renderSettingsPreviewPanel(cfg *AppConfig) {
	bName := strings.ToUpper(cfg.Get("General", "browser", "chrome"))
	cnlOn := cfg.GetBool("Behavior", "instant_cnl", true)
	invis := cfg.Get("Behavior", "resolve_mode", "invisible") == "invisible"
	saveFileOn := cfg.GetBool("Output", "save_to_file", true)
	clipOn := cfg.GetBool("Output", "copy_to_clipboard", false)
	keepOn := cfg.GetBool("Session", "keep_session_across_containers", true)
	skipOn := cfg.GetBool("Behavior", "skip_offline_links", false)

	cnlStr := TextMuted + "OFF" + Reset
	if cnlOn {
		cnlStr = Bold + AccentGreen + "ON" + Reset
	}
	resStr := Bold + AccentLavender + "SINGLE TAB" + Reset
	if invis {
		resStr = Bold + AccentTeal + "INVISIBLE" + Reset
	}
	saveStr := Bold + AccentAmber + "OFF" + Reset
	if saveFileOn {
		saveStr = Bold + AccentGreen + "TXT" + Reset
	}
	clipStr := TextMuted + "OFF" + Reset
	if clipOn {
		clipStr = Bold + AccentGreen + "ON" + Reset
	}
	outModeStr := saveStr + TextMuted + " / Clip: " + Reset + clipStr
	sessStr := Bold + AccentAmber + "RESET EACH" + Reset
	if keepOn {
		sessStr = Bold + AccentGreen + "KEEP ALIVE" + Reset
	}
	skipStr := TextMuted + "NO" + Reset
	if skipOn {
		skipStr = Bold + AccentAmber + "YES" + Reset
	}

	innerContentWidth := UIWidth - 6
	colW := innerContentWidth / 3

	row1Col1 := padRight(TextMuted+"Browser      :"+Reset+" "+Bold+AccentLavender+bName+Reset, colW)
	row1Col2 := padRight(TextMuted+"Resolver    :"+Reset+" "+resStr, colW)
	row1Col3 := padRight(TextMuted+"Session Mode :"+Reset+" "+sessStr, innerContentWidth-(colW*2))

	row2Col1 := padRight(TextMuted+"Save / Copy  :"+Reset+" "+outModeStr, colW)
	row2Col2 := padRight(TextMuted+"Instant CNL :"+Reset+" "+cnlStr, colW)
	row2Col3 := padRight(TextMuted+"Skip Offline :"+Reset+" "+skipStr, innerContentWidth-(colW*2))

	title := TextMuted + "Current Settings Preview (Press " + Bold + AccentMauve + "S" + Reset + TextMuted + " to Customize)" + Reset
	printPanel([]string{
		row1Col1 + row1Col2 + row1Col3,
		row2Col1 + row2Col2 + row2Col3,
	}, title, BorderSubtle, 0, 2)
}

func renderContainerInfoPanel(containerTitle string, totalLinks int, totalHosts int, hostName string, hostLinks int, showCNLBadge bool) {
	innerContentWidth := UIWidth - 6

	cnlSegment := ""
	if showCNLBadge {
		cnlSegment = fmt.Sprintf(" %s│%s %s⚡ CNL%s", BorderSubtle, Reset, Bold+AccentAmber, Reset)
	}

	var rightText string
	if hostName != "" {
		rightText = fmt.Sprintf("%s %s│%s %sFound:%s %s%d%s %slinks%s %s│%s %sHost:%s %s%s%s",
			cnlSegment,
			BorderSubtle, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, hostLinks, Reset,
			TextMuted, Reset,
			BorderSubtle, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, hostName, Reset)
	} else if totalHosts <= 1 {
		rightText = fmt.Sprintf("%s %s│%s %sFound:%s %s%d%s %slinks%s",
			cnlSegment,
			BorderSubtle, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, totalLinks, Reset,
			TextMuted, Reset)
	} else {
		rightText = fmt.Sprintf("%s %s│%s %sFound:%s %s%d%s %slinks,%s %s%d%s %shosts%s",
			cnlSegment,
			BorderSubtle, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, totalLinks, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, totalHosts, Reset,
			TextMuted, Reset)
	}

	rightW := visibleWidth(rightText)
	maxLeftW := innerContentWidth - rightW
	if maxLeftW < 15 {
		maxLeftW = 15
	}

	leftPrefix := TextMuted + "Container:" + Reset + " "
	maxTitleW := maxLeftW - visibleWidth(leftPrefix)
	truncTitle := containerTitle
	if runewidth.StringWidth(truncTitle) > maxTitleW && maxTitleW > 1 {
		truncTitle = runewidth.Truncate(truncTitle, maxTitleW-1, "…")
	}
	leftText := leftPrefix + Bold + TextMain + truncTitle + Reset

	spaceCount := innerContentWidth - visibleWidth(leftText) - rightW
	if spaceCount < 0 {
		spaceCount = 0
	}

	line := leftText + strings.Repeat(" ", spaceCount) + rightText
	printPanel([]string{line}, "", BorderSubtle, 0, 2)
}

// ==============================================================================
// CONFIGURATION MANAGEMENT & VALIDATOR (1-TO-1 MATCH WITH SETTINGS MENU)
// ==============================================================================

type SettingOption struct {
	Value string
	Label string
	Desc  string
}

type SettingMeta struct {
	ID      string
	Section string
	Key     string
	Title   string
	Info    string
	Warning string
	Options []SettingOption
}

var SettingsMetadata = map[string]SettingMeta{
	"1": {
		ID:      "1",
		Section: "General",
		Key:     "browser",
		Title:   "Web Browser",
		Info:    "Select which installed web browser should be launched.",
		Warning: "Only browsers installed on your PC can be selected.",
		Options: []SettingOption{
			{"chrome", "Google Chrome", "Recommended"},
			{"msedge", "Microsoft Edge", "Pre-installed on Windows"},
			{"brave", "Brave Browser", "Auto-detects installation path"},
			{"chromium", "Chromium", "Uses installed or auto-detected Chromium"},
		},
	},
	"2": {
		ID:      "2",
		Section: "General",
		Key:     "debug_mode",
		Title:   "Debug Logging Mode",
		Info:    "Controls how much technical detail is printed in the console.",
		Warning: "Keep OFF for a clean progress bar UI. Turn ON only if links fail and you need to debug.",
		Options: []SettingOption{
			{"false", "OFF", "Clean App UI with Progress Bar (Recommended)"},
			{"true", "ON", "Verbose Debug Logs (Shows every redirect hop, HTTP header & ad block)"},
		},
	},
	"3": {
		ID:      "3",
		Section: "General",
		Key:     "check_for_updates",
		Title:   "Check Updates on Startup",
		Info:    "Automatically checks GitHub Releases in the background when the app launches.",
		Warning: "If OFF, you can still check for updates manually anytime on the About [I] page.",
		Options: []SettingOption{
			{"true", "ON", "Automatically check for new releases on startup (Recommended)"},
			{"false", "OFF", "Disable startup update checks (Manual check only via About page)"},
		},
	},
	"4": {
		ID:      "4",
		Section: "Behavior",
		Key:     "instant_cnl",
		Title:   "Instant CNL Decryption",
		Info:    "Instantly decrypts Click'n'Load (CNL) payloads locally in memory using native AES-128-CBC.",
		Warning: "Keep ON for instant decryption when a container has CNL. Turn OFF to force manual link-by-link resolution.",
		Options: []SettingOption{
			{"true", "ON", "Instantly decrypt matched Click'n'Load payloads (Recommended)"},
			{"false", "OFF", "Ignore CNL payloads and resolve every link manually one by one"},
		},
	},
	"5": {
		ID:      "5",
		Section: "Behavior",
		Key:     "resolve_mode",
		Title:   "Link Resolution Method",
		Info:    "Controls how Filecrypt '/Link/' -> '/Go/' redirects are followed when manual resolution is used.",
		Warning: "'Invisible' resolves in memory with ZERO screen flashing. 'Single Tab' uses one background tab.",
		Options: []SettingOption{
			{"invisible", "INVISIBLE", "Zero-Flash In-Memory Resolver (Recommended - Fastest & Easy on Eyes)"},
			{"single_tab", "SINGLE TAB", "Uses One Persistent Dark Background Tab (Fallback if Invisible is blocked)"},
		},
	},
	"6": {
		ID:      "6",
		Section: "Behavior",
		Key:     "skip_offline_links",
		Title:   "Skip Offline / Dead Links",
		Info:    "Controls whether rows marked with a Red Offline icon on Filecrypt are skipped.",
		Warning: "Sometimes Filecrypt falsely marks working links as offline. Keep NO if you want every link.",
		Options: []SettingOption{
			{"false", "NO", "Decrypt All Links for Selected Host (Recommended - Even if marked red/offline)"},
			{"true", "YES", "Automatically Skip Links Marked Offline (Red Status Icon)"},
		},
	},
	"7": {
		ID:      "7",
		Section: "Output",
		Key:     "save_to_file",
		Title:   "Save Decrypted URLs to .txt File",
		Info:    "Controls whether decrypted URLs are saved as .txt files on your disk.",
		Warning: "Turn OFF if you only want to copy/paste links from the console or clipboard without leaving files on disk.",
		Options: []SettingOption{
			{"true", "YES", "Save decrypted URLs to .txt files in your Save Directory (Recommended)"},
			{"false", "NO", "Do NOT save files to disk (Show in console & use [C] / Auto-Copy only)"},
		},
	},
	"8": {
		ID:      "8",
		Section: "Output",
		Key:     "copy_to_clipboard",
		Title:   "Auto-Copy Decrypted URLs to Clipboard",
		Info:    "Automatically copies decrypted URLs to your Windows Clipboard when decryption finishes.",
		Warning: "If YES, whatever text you currently have copied in your clipboard will be overwritten.",
		Options: []SettingOption{
			{"false", "NO", "Do NOT touch my clipboard automatically (You can still press [C] manually)"},
			{"true", "YES", "Copy decrypted URLs to Windows Clipboard automatically"},
		},
	},
	"9": {
		ID:      "9",
		Section: "Output",
		Key:     "include_container_title_in_filename",
		Title:   "Include Container Title in Saved Filename",
		Info:    "Uses the container's title in the .txt filename (e.g. 'Show_Name_1080p_mega_nz.txt').",
		Warning: "If NO, files save as 'decrypted_mega_nz.txt' and WILL OVERWRITE previous containers from the same host!",
		Options: []SettingOption{
			{"true", "YES", "Save as '<Container_Title>_<Host>.txt' (Recommended - Prevents Overwriting!)"},
			{"false", "NO", "Save as 'decrypted_<Host>.txt' (Warning: Overwrites previous file for same host!)"},
		},
	},
	"11": {
		ID:      "11",
		Section: "Session",
		Key:     "keep_session_across_containers",
		Title:   "Session Persistence Across Containers ('N')",
		Info:    "Filecrypt uses a temporary session cookie (PHPSESSID) that only lives while the browser stays open.",
		Warning: "If KEEP ALIVE, pressing 'N' keeps the browser open so solved Captchas stay remembered! (Closing browser resets Captchas).",
		Options: []SettingOption{
			{"true", "KEEP ALIVE", "Keep Browser Open & Remember Solved Captchas During Session (Recommended)"},
			{"false", "RESET EACH", "Clear Cookies & Start Fresh on Every New Container (Forces New Captcha)"},
		},
	},
}

var ConfigSectionsOrder = []string{"General", "Behavior", "Output", "Session"}

var DefaultConfigMap = map[string]map[string]string{
	"General": {
		"browser":           "chrome",
		"debug_mode":        "false",
		"check_for_updates": "true",
	},
	"Behavior": {
		"instant_cnl":        "true",
		"resolve_mode":       "invisible",
		"skip_offline_links": "false",
	},
	"Output": {
		"save_to_file":                        "true",
		"copy_to_clipboard":                   "false",
		"include_container_title_in_filename": "true",
		"save_directory":                      "./decrypted_links",
	},
	"Session": {
		"keep_session_across_containers": "true",
	},
}

type AppConfig struct {
	mu   sync.RWMutex
	data map[string]map[string]string
}

func NewAppConfig() *AppConfig {
	c := &AppConfig{data: make(map[string]map[string]string)}
	for sec, kv := range DefaultConfigMap {
		c.data[sec] = make(map[string]string)
		for k, v := range kv {
			c.data[sec][k] = v
		}
	}
	c.data["General"]["browser"] = getFirstInstalledBrowser()
	return c
}

func (c *AppConfig) HasSection(sec string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.data[sec]
	return ok
}

func (c *AppConfig) HasOption(sec, key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if m, ok := c.data[sec]; ok {
		_, ok2 := m[key]
		return ok2
	}
	return false
}

func (c *AppConfig) Get(sec, key, fallback string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if m, ok := c.data[sec]; ok {
		if v, ok2 := m[key]; ok2 {
			return v
		}
	}
	return fallback
}

func (c *AppConfig) GetBool(sec, key string, fallback bool) bool {
	val := strings.ToLower(strings.TrimSpace(c.Get(sec, key, "")))
	switch val {
	case "true", "yes", "1", "on":
		return true
	case "false", "no", "0", "off":
		return false
	default:
		return fallback
	}
}

func (c *AppConfig) Set(sec, key, val string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.data[sec]; !ok {
		c.data[sec] = make(map[string]string)
	}
	c.data[sec][key] = val
}

func writeCleanConfigFile(cfg *AppConfig) {
	_ = os.MkdirAll(AppDataDir, 0755)
	content := fmt.Sprintf(`# ====================================================================
# FILECRYPT DECRYPTOR %s - CONFIGURATION FILE
# Author     : %s
# Repository : %s
# License    : %s
# Tip: You can edit these settings safely inside the app by pressing 'S'!
# ====================================================================

[General]
# [1] Web Browser — Allowed: chrome, msedge, brave, chromium  (Recommended: chrome)
browser = %s

# [2] Debug Logging Mode — Allowed: true, false  (Recommended: false for clean UI)
debug_mode = %s

# [3] Check Updates on Startup — Allowed: true, false  (Recommended: true)
check_for_updates = %s

[Behavior]
# [4] Instant CNL Decryption — Allowed: true, false  (Recommended: true for instant Click'n'Load decryption!)
instant_cnl = %s

# [5] Link Resolution Method — Allowed: invisible, single_tab  (Recommended: invisible for ZERO tab flashing!)
resolve_mode = %s

# [6] Skip Offline / Dead Links — Allowed: true, false  (Recommended: false in case Filecrypt falsely reports a link offline)
skip_offline_links = %s

[Output]
# [7] Save URLs to .txt File — Allowed: true, false  (Set to false if you only want to copy/paste links without saving .txt files to disk)
save_to_file = %s

# [8] Auto-Copy URLs to Clipboard — Allowed: true, false  (Recommended: false so your clipboard isn't overwritten unexpectedly)
copy_to_clipboard = %s

# [9] Include Container Title in File — Allowed: true, false  (Recommended: true! If false, 'decrypted_mega_nz.txt' gets overwritten by new containers!)
include_container_title_in_filename = %s

# [10] Change Save Directory — Folder where decrypted .txt files are saved (relative to the .exe folder, or an absolute path)
save_directory = %s

[Session]
# [11] Session Mode on New Container — Allowed: true, false  (Recommended: true - Keeps browser open when pressing 'N' so solved Captchas are remembered!)
# Note: Closing the browser window always ends Filecrypt's temporary PHPSESSID session cookie.
keep_session_across_containers = %s
`,
		AppVersion,
		AppAuthor,
		AppRepoURL,
		AppLicense,
		cfg.Get("General", "browser", getFirstInstalledBrowser()),
		cfg.Get("General", "debug_mode", "false"),
		cfg.Get("General", "check_for_updates", "true"),
		cfg.Get("Behavior", "instant_cnl", "true"),
		cfg.Get("Behavior", "resolve_mode", "invisible"),
		cfg.Get("Behavior", "skip_offline_links", "false"),
		cfg.Get("Output", "save_to_file", "true"),
		cfg.Get("Output", "copy_to_clipboard", "false"),
		cfg.Get("Output", "include_container_title_in_filename", "true"),
		cfg.Get("Output", "save_directory", "./decrypted_links"),
		cfg.Get("Session", "keep_session_across_containers", "true"),
	)
	_ = os.WriteFile(ConfigPath, []byte(content), 0644)
}

func resetConfigToDefaults() *AppConfig {
	cfg := NewAppConfig()
	writeCleanConfigFile(cfg)
	return cfg
}

func parseRawINI(path string) (*AppConfig, error) {
	rawBytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &AppConfig{data: make(map[string]map[string]string)}
	lines := strings.Split(string(rawBytes), "\n")
	currentSec := ""
	for idx, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("line %d: malformed section header '%s'", idx+1, line)
			}
			currentSec = strings.TrimSpace(line[1 : len(line)-1])
			if _, ok := cfg.data[currentSec]; !ok {
				cfg.data[currentSec] = make(map[string]string)
			}
			continue
		}
		eqIdx := strings.Index(line, "=")
		if eqIdx == -1 || currentSec == "" {
			return nil, fmt.Errorf("line %d: invalid syntax '%s'", idx+1, line)
		}
		k := strings.TrimSpace(line[:eqIdx])
		v := strings.TrimSpace(line[eqIdx+1:])
		cfg.data[currentSec][k] = v
	}
	return cfg, nil
}

func validateAndLoadConfig() *AppConfig {
	if _, err := os.Stat(ConfigPath); os.IsNotExist(err) {
		return resetConfigToDefaults()
	}

	reader := bufio.NewReader(os.Stdin)

	for {
		var errs []string
		needsCleanRewrite := false

		cfg, parseErr := parseRawINI(ConfigPath)
		if parseErr != nil {
			errs = append(errs, fmt.Sprintf("File syntax corrupted: %v", parseErr))
		}

		if len(errs) == 0 {
			// Detect any deprecated legacy keys (executable_path, profile_directory, request_delay)
			for sec, kv := range cfg.data {
				defaultKeys, secExists := DefaultConfigMap[sec]
				if !secExists {
					needsCleanRewrite = true
					continue
				}
				for k := range kv {
					if _, kExists := defaultKeys[k]; !kExists {
						needsCleanRewrite = true
					}
				}
			}

			// Silently backfill newly added v2.1.0 keys when upgrading from older configs
			if cfg.HasSection("General") && !cfg.HasOption("General", "check_for_updates") {
				cfg.Set("General", "check_for_updates", DefaultConfigMap["General"]["check_for_updates"])
				needsCleanRewrite = true
			}
			if cfg.HasSection("Behavior") && !cfg.HasOption("Behavior", "instant_cnl") {
				cfg.Set("Behavior", "instant_cnl", DefaultConfigMap["Behavior"]["instant_cnl"])
				needsCleanRewrite = true
			}

			for _, sec := range ConfigSectionsOrder {
				keys := DefaultConfigMap[sec]
				if !cfg.HasSection(sec) {
					errs = append(errs, fmt.Sprintf("Missing section: [%s]", sec))
					continue
				}
				for k := range keys {
					if !cfg.HasOption(sec, k) {
						errs = append(errs, fmt.Sprintf("Missing setting: [%s] %s", sec, k))
					}
				}
			}

			for slot := 1; slot <= MaxSettingsSlots; slot++ {
				id := strconv.Itoa(slot)
				meta, exists := SettingsMetadata[id]
				if !exists {
					continue
				}
				sec, k := meta.Section, meta.Key
				if cfg.HasOption(sec, k) {
					val := strings.ToLower(strings.TrimSpace(cfg.Get(sec, k, "")))
					var allowed []string
					isValid := false
					for _, opt := range meta.Options {
						allowed = append(allowed, opt.Value)
						if val == opt.Value {
							isValid = true
						}
					}
					if !isValid {
						errs = append(errs, fmt.Sprintf("[%s] %s = '%s' is invalid! (Allowed: %s)", sec, k, val, strings.Join(allowed, ", ")))
					} else {
						if sec == "General" && k == "browser" && !isBrowserInstalled(val) {
							fallbackB := getFirstInstalledBrowser()
							if isBrowserInstalled(fallbackB) {
								val = fallbackB
								needsCleanRewrite = true
							}
						}
						cfg.Set(sec, k, val)
					}
				}
			}
		}

		if len(errs) == 0 {
			if needsCleanRewrite {
				writeCleanConfigFile(cfg)
			}
			return cfg
		}

		clearScreen()
		setWindowTitle("Config Validator Warning")
		var lines []string
		lines = append(lines, Bold+AccentAmber+"Your config.ini has corrupted or invalid settings:"+Reset)
		lines = append(lines, "")
		for _, e := range errs {
			lines = append(lines, "  "+AccentCoral+"•"+Reset+" "+TextMain+e+Reset)
		}
		lines = append(lines, "")
		lines = append(lines, "  "+Bold+AccentTeal+"[R]"+Reset+" "+TextMain+"Reset to Recommended Default Settings "+AccentGreen+"(Recommended)"+Reset)
		lines = append(lines, "  "+Bold+AccentTeal+"[F]"+Reset+" "+TextMain+"Fix Only Invalid Values & Keep My Other Settings"+Reset)
		lines = append(lines, "  "+Bold+AccentTeal+"[E]"+Reset+" "+TextMain+"Open config.ini in Notepad to Fix Manually"+Reset)

		printPanel(lines, Bold+AccentCoral+"Config Validator Warning"+Reset, AccentCoral, 1, 2)

		fmt.Printf("\n  %sChoose an option [R / F / E] (default: R): %s", AccentTeal, Reset)
		inp, _ := reader.ReadString('\n')
		choice := strings.ToUpper(strings.TrimSpace(inp))

		if choice == "E" {
			if runtime.GOOS == "windows" {
				_ = exec.Command("notepad.exe", ConfigPath).Start()
			}
			fmt.Printf("  %sPress Enter after saving config.ini in Notepad...%s", AccentAmber, Reset)
			_, _ = reader.ReadString('\n')
			continue
		} else if choice == "F" && cfg != nil {
			fixedCfg := NewAppConfig()
			for sec, keys := range DefaultConfigMap {
				for k, defaultVal := range keys {
					if cfg.HasOption(sec, k) {
						fixedCfg.Set(sec, k, strings.TrimSpace(cfg.Get(sec, k, defaultVal)))
					} else {
						fixedCfg.Set(sec, k, defaultVal)
					}
				}
			}
			for slot := 1; slot <= MaxSettingsSlots; slot++ {
				meta, exists := SettingsMetadata[strconv.Itoa(slot)]
				if !exists {
					continue
				}
				sec, k := meta.Section, meta.Key
				defaultVal, hasDefault := DefaultConfigMap[sec][k]
				if !hasDefault && len(meta.Options) > 0 {
					defaultVal = meta.Options[0].Value
				}
				val := strings.ToLower(fixedCfg.Get(sec, k, ""))
				valid := false
				for _, opt := range meta.Options {
					if val == opt.Value {
						valid = true
						break
					}
				}
				if !valid && hasDefault {
					if sec == "General" && k == "browser" {
						fixedCfg.Set(sec, k, getFirstInstalledBrowser())
					} else {
						fixedCfg.Set(sec, k, defaultVal)
					}
				} else if sec == "General" && k == "browser" && !isBrowserInstalled(val) {
					fixedCfg.Set(sec, k, getFirstInstalledBrowser())
				}
			}
			writeCleanConfigFile(fixedCfg)
			return fixedCfg
		} else {
			return resetConfigToDefaults()
		}
	}
}

func isDebug(cfg *AppConfig) bool {
	if cfg == nil {
		return false
	}
	return cfg.GetBool("General", "debug_mode", false)
}

func logMsg(msg string, level string, cfg *AppConfig) {
	if level == "DEBUG" && (cfg == nil || !isDebug(cfg)) {
		return
	}
	timestamp := time.Now().Format("15:04:05")
	col := TextMain
	switch level {
	case "INFO":
		col = AccentTeal
	case "SUCCESS":
		col = AccentGreen
	case "WARN":
		col = AccentAmber
	case "ERROR":
		col = AccentCoral
	case "DEBUG":
		col = TextMuted
	}
	fmt.Printf("  %s%s%s  %s%s%-7s%s  %s%s%s\n",
		TextMuted, timestamp, Reset,
		Bold, col, level, Reset,
		TextMain, msg, Reset)
}

// ==============================================================================
// SYSTEM HELPERS & KEYBOARD INPUT READERS (WITH INSTANT PASTE DRAIN)
// ==============================================================================

func copyTextToClipboard(text string) bool {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("clip")
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return false
		}
		if err := cmd.Start(); err != nil {
			return false
		}
		_, _ = io.WriteString(stdin, text)
		_ = stdin.Close()
		return cmd.Wait() == nil
	}
	return false
}

func openFolderInExplorer(folderPath string) {
	_ = os.MkdirAll(folderPath, 0755)
	if runtime.GOOS == "windows" {
		_ = exec.Command("explorer", folderPath).Start()
	}
}

func openURLInBrowser(targetURL string) {
	if runtime.GOOS == "windows" {
		_ = exec.Command("explorer", targetURL).Start()
	}
}

func readTextWithEsc(prompt string) (string, bool) {
	text, ok, _ := readTextWithEscOrRefresh(prompt, nil, nil)
	return text, ok
}

func readTextWithEscOrRefresh(prompt string, instantKeys []string, refreshCheckFn func() bool) (string, bool, bool) {
	fmt.Print(prompt)

	if runtime.GOOS != "windows" {
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		return strings.TrimSpace(line), true, false
	}

	drainKeyboardBuffer()

	instantSet := make(map[string]bool)
	for _, k := range instantKeys {
		instantSet[strings.ToUpper(strings.TrimSpace(k))] = true
	}

	var chars []rune
	for {
		// If the user has NOT typed a single character yet (len(chars) == 0) and a background
		// update just became available, signal the Home screen to refresh immediately!
		if len(chars) == 0 && refreshCheckFn != nil && refreshCheckFn() {
			return "", false, true
		}

		for kbhit() {
			ch := getwch()

			if ch == 0x03 {
				exitCleanly()
			}

			if ch == 0x1b {
				time.Sleep(80 * time.Millisecond)
				drainKeyboardBuffer()
				fmt.Printf(" %s(Cancelled)%s\n", AccentAmber, Reset)
				return "", false, false
			}

			if ch == 0x00 || ch == 0xe0 {
				if kbhit() {
					getwch()
				}
				continue
			}

			if ch == '\r' || ch == '\n' {
				fmt.Print("\n")
				return strings.TrimSpace(string(chars)), true, false
			}

			if ch == 0x08 || ch == 0x7f {
				if len(chars) > 0 {
					chars = chars[:len(chars)-1]
					fmt.Print("\b \b")
				}
				continue
			}

			if unicode.IsPrint(ch) {
				chUp := strings.ToUpper(string(ch))
				if len(chars) == 0 && instantSet[chUp] {
					// Brief 25ms check so a clipboard paste is never mistaken for a single keypress
					time.Sleep(25 * time.Millisecond)
					if !kbhit() {
						fmt.Printf("%s%s%s\n", Bold+AccentTeal, chUp, Reset)
						return chUp, true, false
					}
				}
				chars = append(chars, ch)
				fmt.Print(string(ch))
			}
		}
		time.Sleep(15 * time.Millisecond)
	}
}

func readTextWithEscAndAbort(prompt string, instantKeys []string, abortCheckFn func() bool) (string, bool) {
	fmt.Print(prompt)

	if runtime.GOOS != "windows" {
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		return strings.TrimSpace(line), true
	}

	drainKeyboardBuffer()

	instantSet := make(map[string]bool)
	for _, k := range instantKeys {
		instantSet[strings.ToUpper(strings.TrimSpace(k))] = true
	}

	var chars []rune
	for {
		if abortCheckFn != nil && abortCheckFn() {
			fmt.Print("\n")
			return "", false
		}
		for kbhit() {
			ch := getwch()

			if ch == 0x03 {
				exitCleanly()
			}

			if ch == 0x1b {
				time.Sleep(80 * time.Millisecond)
				drainKeyboardBuffer()
				fmt.Printf(" %s(Cancelled)%s\n", AccentAmber, Reset)
				return "", false
			}

			if ch == 0x00 || ch == 0xe0 {
				if kbhit() {
					getwch()
				}
				continue
			}

			if ch == '\r' || ch == '\n' {
				fmt.Print("\n")
				return strings.TrimSpace(string(chars)), true
			}

			if ch == 0x08 || ch == 0x7f {
				if len(chars) > 0 {
					chars = chars[:len(chars)-1]
					fmt.Print("\b \b")
				}
				continue
			}

			if unicode.IsPrint(ch) {
				chUp := strings.ToUpper(string(ch))
				if len(chars) == 0 && instantSet[chUp] {
					time.Sleep(25 * time.Millisecond)
					if !kbhit() {
						fmt.Printf("%s%s%s\n", Bold+AccentTeal, chUp, Reset)
						return chUp, true
					}
				}
				chars = append(chars, ch)
				fmt.Print(string(ch))
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func parseLinkSelectionInput(input string, maxNum int) ([]int, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, errors.New("empty selection")
	}
	if strings.EqualFold(trimmed, "A") || strings.EqualFold(trimmed, "ALL") {
		res := make([]int, maxNum)
		for i := 1; i <= maxNum; i++ {
			res[i-1] = i
		}
		return res, nil
	}

	normalized := strings.ReplaceAll(trimmed, ";", ",")
	tokens := strings.FieldsFunc(normalized, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})

	seen := make(map[int]bool)
	var result []int

	for _, tok := range tokens {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if strings.Contains(tok, "-") {
			parts := strings.SplitN(tok, "-", 2)
			start, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err1 != nil || err2 != nil || start < 1 || end < 1 || start > maxNum || end > maxNum {
				return nil, fmt.Errorf("invalid range '%s' (valid: 1-%d)", tok, maxNum)
			}
			if start > end {
				start, end = end, start
			}
			for n := start; n <= end; n++ {
				if !seen[n] {
					seen[n] = true
					result = append(result, n)
				}
			}
		} else {
			num, err := strconv.Atoi(tok)
			if err != nil || num < 1 || num > maxNum {
				return nil, fmt.Errorf("invalid link number '%s' (valid: 1-%d)", tok, maxNum)
			}
			if !seen[num] {
				seen[num] = true
				result = append(result, num)
			}
		}
	}

	if len(result) == 0 {
		return nil, errors.New("no valid link numbers selected")
	}
	return result, nil
}

func waitForSingleKey(prompt string, validLetters []string, maxNum int, abortCheckFn func() bool, allowEsc bool) string {
	fmt.Print(prompt)

	if runtime.GOOS != "windows" {
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		return strings.ToUpper(strings.TrimSpace(line))
	}

	drainKeyboardBuffer()

	validSet := make(map[string]bool)
	for _, l := range validLetters {
		validSet[strings.ToUpper(l)] = true
	}

	buffer := ""
	var digitDeadline time.Time

	for {
		if abortCheckFn != nil && abortCheckFn() {
			fmt.Print("\n")
			return ""
		}

		if buffer != "" && !digitDeadline.IsZero() && time.Now().After(digitDeadline) {
			fmt.Print("\n")
			return buffer
		}

		if kbhit() {
			ch := getwch()

			if ch == 0x03 {
				exitCleanly()
			}

			if ch == 0x1b && allowEsc {
				time.Sleep(80 * time.Millisecond)
				drainKeyboardBuffer()
				fmt.Printf("%sEsc%s\n", AccentAmber, Reset)
				return "ESC"
			}

			if ch == 0x00 || ch == 0xe0 {
				if kbhit() {
					getwch()
				}
				continue
			}

			if ch == 0x08 || ch == 0x7f {
				if len(buffer) > 0 {
					buffer = buffer[:len(buffer)-1]
					fmt.Print("\b \b")
					if buffer == "" {
						digitDeadline = time.Time{}
					} else {
						digitDeadline = time.Now().Add(700 * time.Millisecond)
					}
				}
				continue
			}

			if ch == '\r' || ch == '\n' {
				if buffer != "" {
					fmt.Print("\n")
					return buffer
				}
				continue
			}

			chUp := strings.ToUpper(string(ch))
			if buffer == "" && validSet[chUp] {
				time.Sleep(80 * time.Millisecond)
				drainKeyboardBuffer()
				fmt.Printf("%s%s%s\n", Bold+AccentTeal, chUp, Reset)
				return chUp
			}

			if maxNum > 0 && unicode.IsDigit(ch) {
				if buffer == "" && ch == '0' {
					continue
				}
				buffer += string(ch)
				fmt.Print(string(ch))

				valTimes10, _ := strconv.Atoi(buffer + "0")
				if valTimes10 > maxNum {
					fmt.Print("\n")
					return buffer
				}

				digitDeadline = time.Now().Add(700 * time.Millisecond)
			}
		}

		time.Sleep(25 * time.Millisecond)
	}
}

// ==============================================================================
// INTERACTIVE MENUS: DEDICATED UPDATE PAGE, ABOUT/LICENSE & SETTINGS
// ==============================================================================

func showDedicatedUpdateScreen(session *SessionHolder, parentPath string) {
	statusBanner := ""
	statusBorder := AccentAmber
	updateCompleted := false

	for {
		upInfo := getUpdateInfo()
		if !upInfo.Available && !updateCompleted {
			return
		}

		printAppHeader(fmt.Sprintf("%s / Update Available", parentPath), true, "Update Available")

		releaseDateStr := ""
		if upInfo.ReleaseDate != "" {
			releaseDateStr = fmt.Sprintf("  %s(Released: %s)%s", TextMuted, upInfo.ReleaseDate, Reset)
		}

		sizeStr := ""
		if upInfo.AssetSize > 0 {
			sizeMB := float64(upInfo.AssetSize) / (1024 * 1024)
			sizeStr = fmt.Sprintf("  %s(%.1f MB)%s", TextMuted, sizeMB, Reset)
		}

		infoLines := []string{
			TextMuted + "Installed Version :" + Reset + "  " + Bold + TextMain + AppVersion + Reset,
			TextMuted + "Latest Release    :" + Reset + "  " + Bold + AccentGreen + upInfo.LatestVersion + Reset + releaseDateStr,
			TextMuted + "Target Package    :" + Reset + "  " + Bold + AccentTeal + upInfo.AssetName + Reset + sizeStr,
		}
		infoTitle := Bold + TextMain + "Update Available" + Reset
		printPanel(infoLines, infoTitle, BorderAccent, 1, 2)

		hasBanner := statusBanner != ""
		if hasBanner {
			printDismissiblePanel([]string{"  " + statusBanner}, "", statusBorder, 0, 1)
		}

		cols := []tableCol{
			{Header: "Key", Width: 6, Justify: "center", NoWrap: true},
			{Header: "Action", Width: 28, Justify: "left", NoWrap: true},
			{Header: "Description", Width: 0, Justify: "left", NoWrap: false},
		}

		var rows []tableRow
		if updateCompleted {
			rows = append(rows, tableRow{Cells: []string{
				Bold + AccentGreen + "[R]" + Reset,
				Bold + TextMain + "Restart Application Now" + Reset,
				TextMuted + "Launch the newly installed " + upInfo.LatestVersion + " executable immediately" + Reset,
			}})
		} else {
			rows = append(rows, tableRow{Cells: []string{
				Bold + AccentGreen + "[U]" + Reset,
				Bold + TextMain + "Download & Install Now" + Reset,
				TextMuted + "Auto-download, verify SHA-256 checksum & replace .exe" + Reset,
			}})
		}

		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[G]" + Reset,
			TextMain + "Download from GitHub" + Reset,
			fmt.Sprintf("%sDirectly download %s in your browser%s", TextMuted, upInfo.AssetName, Reset),
		}})
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentLavender + "[C]" + Reset,
			TextMain + "View Changelog on GitHub" + Reset,
			TextMuted + "Open release notes & release page in your browser" + Reset,
		}})
		rows = append(rows, tableRow{IsSection: true})
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentAmber + "[Esc]" + Reset,
			TextMuted + "Back" + Reset,
			TextMuted + "Return to " + parentPath + Reset,
		}})

		actionTitle := TextMuted + "Select an Action" + Reset
		printPanel(renderTable(cols, rows, false, UIWidth-4), actionTitle, BorderSubtle, 0, 1)

		var validKeys []string
		var promptText string
		if updateCompleted {
			validKeys = []string{"R", "G", "C", "B"}
			promptText = fmt.Sprintf("\n  %sPress [R] Restart Now, [G] Download, [C] Changelog, or [Esc] to return: %s", AccentTeal, Reset)
		} else {
			validKeys = []string{"U", "G", "C", "B"}
			promptText = fmt.Sprintf("\n  %sPress [U] Download & Install Now, [G] Download, [C] Changelog, or [Esc]: %s", AccentTeal, Reset)
		}
		if hasBanner {
			validKeys = append(validKeys, "D")
		}

		key := waitForSingleKey(promptText, validKeys, 0, nil, true)
		if key == "ESC" || key == "B" || key == "" {
			return
		} else if key == "D" && hasBanner {
			statusBanner = ""
			continue
		} else if key == "C" {
			targetURL := upInfo.ReleasePageURL
			if targetURL == "" {
				targetURL = AppReleasesURL
			}
			openURLInBrowser(targetURL)
			statusBanner = fmt.Sprintf("%s✓ Opened release changelog in your browser.%s", AccentGreen, Reset)
			statusBorder = AccentGreen
		} else if key == "G" {
			targetURL := upInfo.AssetURL
			if targetURL == "" {
				targetURL = upInfo.ReleasePageURL
			}
			if targetURL == "" {
				targetURL = AppReleasesURL
			}
			openURLInBrowser(targetURL)
			statusBanner = fmt.Sprintf("%s✓ Started direct download of %s in your browser.%s", AccentGreen, upInfo.AssetName, Reset)
			statusBorder = AccentGreen
		} else if key == "U" && !updateCompleted {
			ok, msg := performInAppUpdate(upInfo)
			if ok {
				updateCompleted = true
				statusBanner = fmt.Sprintf("%s✓ %s Press [R] to restart into the new version.%s", Bold+AccentGreen, msg, Reset)
				statusBorder = AccentGreen
			} else {
				statusBanner = fmt.Sprintf("%s! %s%s", AccentCoral, msg, Reset)
				statusBorder = AccentCoral
			}
		} else if key == "R" && updateCompleted {
			if err := restartIntoUpdatedBinary(session); err != nil {
				statusBanner = fmt.Sprintf("%s! Could not auto-restart (%v). Please close and re-open the app manually.%s", AccentAmber, err, Reset)
				statusBorder = AccentAmber
			}
		}
	}
}

func showAboutLicenseScreen(session *SessionHolder) {
	statusBanner := ""
	statusBorder := AccentGreen

	for {
		printAppHeader("App / About & License", true, "")

		hasBanner := statusBanner != ""
		if hasBanner {
			printDismissiblePanel([]string{"  " + statusBanner}, "", statusBorder, 0, 1)
		}

		upInfo := getUpdateInfo()
		var updateStatusLine string
		if upInfo.Available {
			updateStatusLine = Bold + AccentAmber + "★ Update Available: " + upInfo.LatestVersion + Reset +
				TextMuted + "  (Press " + Reset + Bold + AccentGreen + "[U]" + Reset + TextMuted + " to open Update Page)" + Reset
		} else if upInfo.Checked && upInfo.LastError == "" {
			updateStatusLine = Bold + AccentGreen + "✓ Up to date (" + AppVersion + ")" + Reset
		} else if upInfo.LastError != "" {
			updateStatusLine = AccentAmber + "○ Could not check (" + upInfo.LastError + ")" + Reset
		} else {
			updateStatusLine = TextMuted + "○ Not checked yet (Press [C] to check for updates)" + Reset
		}

		cmdLine := "  " + Bold + AccentTeal + "[G]" + Reset + " Open GitHub Repository    " +
			Bold + AccentMauve + "[L]" + Reset + " View Repository License    " +
			Bold + AccentLavender + "[C]" + Reset + " Check for Updates"
		if upInfo.Available {
			cmdLine += "    " + Bold + AccentGreen + "[U]" + Reset + " Update Page"
		}
		cmdLine += "    " + Bold + AccentAmber + "[Esc]" + Reset + " Back"

		aboutLines := []string{
			Bold + AccentTeal + AppTitle + " " + AppVersion + Reset,
			"",
			TextMuted + "Author     :" + Reset + "  " + Bold + TextMain + AppAuthor + Reset + "  " + TextMuted + "(" + AppGithubProfile + ")" + Reset,
			TextMuted + "Repository :" + Reset + "  " + Bold + AccentLavender + AppRepoURL + Reset,
			TextMuted + "License    :" + Reset + "  " + Bold + AccentGreen + "GNU General Public License v3.0 (GPL-3.0)" + Reset,
			TextMuted + "Copyright  :" + Reset + "  " + TextMain + "Copyright © " + AppYear + " " + AppAuthor + Reset,
			TextMuted + "Updates    :" + Reset + "  " + updateStatusLine,
			"",
			TextMuted + "This program is free software: you can redistribute it and/or modify it under the terms of" + Reset,
			TextMuted + "the GNU General Public License as published by the Free Software Foundation, either version 3" + Reset,
			TextMuted + "of the License, or (at your option) any later version." + Reset,
			"",
			TextMuted + "This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY;" + Reset,
			TextMuted + "without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE." + Reset,
			TextMuted + "See the GNU General Public License for more details:" + Reset,
			TextMuted + AppLicenseURL + Reset,
			"",
			cmdLine,
		}

		aboutPanelTitle := Bold + TextMain + "About & License" + Reset + TextMuted + " (Application Information & Updates)" + Reset
		printPanel(aboutLines, aboutPanelTitle, BorderSubtle, 1, 2)

		validKeys := []string{"G", "L", "C", "B", "I"}
		promptStr := fmt.Sprintf("\n  %sPress [G] GitHub Repo, [L] License, [C] Check Updates, or [Esc] to return: %s", AccentTeal, Reset)
		if upInfo.Available {
			validKeys = append(validKeys, "U")
			promptStr = fmt.Sprintf("\n  %sPress [U] Update Page, [G] GitHub Repo, [L] License, [C] Check Updates, or [Esc]: %s", AccentTeal, Reset)
		}
		if hasBanner {
			validKeys = append(validKeys, "D")
		}

		key := waitForSingleKey(promptStr, validKeys, 0, nil, true)
		if key == "D" && hasBanner {
			statusBanner = ""
			continue
		} else if key == "G" {
			statusBanner = ""
			openURLInBrowser(AppRepoURL)
			continue
		} else if key == "L" {
			statusBanner = ""
			openURLInBrowser(AppLicenseURL)
			continue
		} else if key == "C" {
			fmt.Printf("\n  %s⠋%s  %sChecking GitHub Releases for updates...%s\n", AccentTeal, Reset, TextMain, Reset)
			res := checkGitHubForUpdates(5 * time.Second)
			if res.LastError != "" {
				statusBanner = fmt.Sprintf("%s! Update check failed: %s%s", AccentAmber, res.LastError, Reset)
				statusBorder = AccentAmber
			} else if res.Available {
				statusBanner = fmt.Sprintf("%s★ New version %s is available! Press [U] to open the Update Page.%s", Bold+AccentAmber, res.LatestVersion, Reset)
				statusBorder = AccentAmber
			} else {
				statusBanner = fmt.Sprintf("%s✓ You are running the latest version (%s)!%s", Bold+AccentGreen, AppVersion, Reset)
				statusBorder = AccentGreen
			}
			continue
		} else if key == "U" && upInfo.Available {
			statusBanner = ""
			showDedicatedUpdateScreen(session, "App / About & License")
			continue
		}
		break
	}
}

func chooseSettingOptionSubmenu(cfg *AppConfig, settingID string, parentPath string) string {
	meta := SettingsMetadata[settingID]
	defaultVal := DefaultConfigMap[meta.Section][meta.Key]
	if defaultVal == "" && len(meta.Options) > 0 {
		defaultVal = meta.Options[0].Value
	}
	isBrowserSetting := meta.Section == "General" && meta.Key == "browser"
	if isBrowserSetting {
		defaultVal = getFirstInstalledBrowser()
	}

	defaultLabel := defaultVal
	for _, opt := range meta.Options {
		if opt.Value == defaultVal {
			defaultLabel = opt.Label
			break
		}
	}

	currentVal := strings.ToLower(strings.TrimSpace(cfg.Get(meta.Section, meta.Key, defaultVal)))
	warningBanner := ""

	if isBrowserSetting && !isBrowserInstalled(currentVal) {
		prevLabel := getBrowserLabel(currentVal)
		fallbackVal := getFirstInstalledBrowser()
		if isBrowserInstalled(fallbackVal) {
			currentVal = fallbackVal
			cfg.Set(meta.Section, meta.Key, currentVal)
			writeCleanConfigFile(cfg)
			warningBanner = fmt.Sprintf("%s! %s is no longer installed; switched to %s.%s",
				AccentAmber, prevLabel, getBrowserLabel(currentVal), Reset)
		}
	}

	for {
		printAppHeader(fmt.Sprintf("%s / %s", parentPath, meta.Title), true, "")

		// High-contrast bold panel title so the setting name stands out clearly
		infoTitle := Bold + TextMain + meta.Title + Reset
		infoLines := []string{
			TextMuted + meta.Info + Reset,
			AccentAmber + "Note: " + meta.Warning + Reset,
		}
		printPanel(infoLines, infoTitle, BorderSubtle, 0, 2)

		hasBanner := warningBanner != ""
		if hasBanner {
			printDismissiblePanel([]string{"  " + warningBanner}, "", AccentAmber, 0, 1)
		}

		var cols []tableCol
		if isBrowserSetting {
			cols = []tableCol{
				{Header: "Key", Width: 6, Justify: "center", NoWrap: true},
				{Header: "Option", Width: 28, Justify: "left", NoWrap: true},
				{Header: "Availability", Width: 16, Justify: "left", NoWrap: true},
				{Header: "Description", Width: 0, Justify: "left", NoWrap: false},
			}
		} else {
			cols = []tableCol{
				{Header: "Key", Width: 6, Justify: "center", NoWrap: true},
				{Header: "Option", Width: 26, Justify: "left", NoWrap: true},
				{Header: "Description", Width: 0, Justify: "left", NoWrap: false},
			}
		}

		var rows []tableRow
		for idx, opt := range meta.Options {
			isCur := opt.Value == currentVal
			installed := true
			if isBrowserSetting {
				installed = isBrowserInstalled(opt.Value)
			}

			keyCell := fmt.Sprintf("%s[%d]%s", Bold+AccentTeal, idx+1, Reset)
			if !installed {
				keyCell = fmt.Sprintf("%s[%d]%s", TextMuted, idx+1, Reset)
			}

			labelCell := TextMain + opt.Label + Reset
			if isCur {
				labelCell = Bold + TextMain + opt.Label + Reset + " " + Bold + AccentGreen + "(CURRENT)" + Reset
			} else if !installed {
				labelCell = TextMuted + opt.Label + Reset
			}

			descCell := TextMuted + opt.Desc + Reset

			if isBrowserSetting {
				availCell := AccentGreen + "● Available" + Reset
				if !installed {
					availCell = AccentCoral + "○ Unavailable" + Reset
				}
				rows = append(rows, tableRow{Cells: []string{keyCell, labelCell, availCell, descCell}})
			} else {
				rows = append(rows, tableRow{Cells: []string{keyCell, labelCell, descCell}})
			}
		}

		rows = append(rows, tableRow{IsSection: true})
		resetDesc := fmt.Sprintf("%sRestore recommended default (%s)%s", TextMuted, defaultLabel, Reset)
		if isBrowserSetting {
			rows = append(rows, tableRow{Cells: []string{
				Bold + AccentLavender + "[R]" + Reset,
				TextMain + "Reset to Default" + Reset,
				"",
				resetDesc,
			}})
			rows = append(rows, tableRow{Cells: []string{
				Bold + AccentAmber + "[Esc]" + Reset,
				TextMuted + "Cancel" + Reset,
				"",
				fmt.Sprintf("%sReturn to Settings (keep %s)%s", TextMuted, getBrowserLabel(currentVal), Reset),
			}})
		} else {
			rows = append(rows, tableRow{Cells: []string{
				Bold + AccentLavender + "[R]" + Reset,
				TextMain + "Reset to Default" + Reset,
				resetDesc,
			}})
			rows = append(rows, tableRow{Cells: []string{
				Bold + AccentAmber + "[Esc]" + Reset,
				TextMuted + "Cancel" + Reset,
				TextMuted + "Return to Settings without changing" + Reset,
			}})
		}

		optionsTitle := TextMuted + "Select an Option" + Reset
		tblLines := renderTable(cols, rows, false, UIWidth-4)
		printPanel(tblLines, optionsTitle, BorderSubtle, 0, 1)

		validKeys := []string{"R", "B"}
		if hasBanner {
			validKeys = append(validKeys, "D")
		}
		choice := waitForSingleKey(
			fmt.Sprintf("\n  %sSelect option [1-%d, R, Esc]: %s", AccentTeal, len(meta.Options), Reset),
			validKeys,
			len(meta.Options), nil, true,
		)

		if choice == "ESC" || choice == "B" || choice == "" {
			return ""
		}
		if choice == "D" && hasBanner {
			warningBanner = ""
			continue
		}

		if choice == "R" {
			cfg.Set(meta.Section, meta.Key, defaultVal)
			if _, isPersistedSection := DefaultConfigMap[meta.Section][meta.Key]; isPersistedSection {
				writeCleanConfigFile(cfg)
			}
			return fmt.Sprintf("%s✓ Reset '%s' to recommended default (%s)%s",
				AccentGreen, meta.Title, Bold+TextMain+defaultLabel+Reset+AccentGreen, Reset)
		}

		if idx, err := strconv.Atoi(choice); err == nil && idx >= 1 && idx <= len(meta.Options) {
			selected := meta.Options[idx-1]
			if isBrowserSetting && !isBrowserInstalled(selected.Value) {
				warningBanner = fmt.Sprintf("%s! %s is not installed on this PC. Please select an available browser (or press Esc to keep %s).%s",
					AccentAmber, selected.Label, getBrowserLabel(currentVal), Reset)
				continue
			}
			cfg.Set(meta.Section, meta.Key, selected.Value)
			if _, isPersistedSection := DefaultConfigMap[meta.Section][meta.Key]; isPersistedSection {
				writeCleanConfigFile(cfg)
			}
			return fmt.Sprintf("%s✓ Updated '%s' to%s %s%s%s",
				AccentGreen, meta.Title, Reset, Bold+TextMain, selected.Label, Reset)
		}

		warningBanner = fmt.Sprintf("%s! Invalid option [%s]. Please select an option between [1] and [%d] (or R to reset).%s",
			AccentAmber, choice, len(meta.Options), Reset)
	}
}

func interactiveSettingsMenu(cfg *AppConfig, parentPath string) {
	statusBanner := ""
	settingsPath := fmt.Sprintf("%s / Settings", parentPath)

	for {
		// Ensure the configured browser is still installed; if uninstalled, fall back cleanly.
		curB := strings.ToLower(strings.TrimSpace(cfg.Get("General", "browser", "chrome")))
		if !isBrowserInstalled(curB) {
			fallbackB := getFirstInstalledBrowser()
			if isBrowserInstalled(fallbackB) {
				prevLabel := getBrowserLabel(curB)
				cfg.Set("General", "browser", fallbackB)
				writeCleanConfigFile(cfg)
				statusBanner = fmt.Sprintf("%s! %s is not installed; automatically switched to %s.%s",
					AccentAmber, prevLabel, getBrowserLabel(fallbackB), Reset)
			}
		}

		printAppHeader(settingsPath, true, "")

		hasBanner := statusBanner != ""
		if hasBanner {
			bannerBorder := AccentGreen
			if strings.Contains(statusBanner, AccentAmber) || strings.Contains(statusBanner, AccentCoral) {
				bannerBorder = AccentAmber
			}
			printDismissiblePanel([]string{"  " + statusBanner}, "", bannerBorder, 0, 1)
		}

		cols := []tableCol{
			{Header: "Key", Width: 6, Justify: "center", NoWrap: true},
			{Header: "Setting", Width: 33, Justify: "left", NoWrap: true},
			{Header: "Current Value", Width: 17, Justify: "left", NoWrap: true},
			{Header: "Notes / Recommendation", Width: 0, Justify: "left", NoWrap: true},
		}

		var rows []tableRow

		// ── GENERAL ── (Merged into top header rule by renderTable)
		rows = append(rows, tableRow{
			IsSection:    true,
			SectionTitle: TextMuted + "General" + Reset,
		})

		// [1] Web Browser
		bVal := strings.ToUpper(cfg.Get("General", "browser", "chrome"))
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[1]" + Reset,
			TextMain + "Web Browser" + Reset,
			Bold + AccentLavender + bVal + Reset,
			TextMuted + "Chrome, Edge, Brave, Chromium" + Reset,
		}})

		// [2] Debug Logging Mode
		dbgOn := cfg.GetBool("General", "debug_mode", false)
		dbgVal := Bold + TextMain + "OFF" + Reset
		dbgNote := TextMuted + "Clean UI (Recommended)" + Reset
		if dbgOn {
			dbgVal = Bold + AccentAmber + "ON" + Reset
			dbgNote = AccentAmber + "Verbose logs active" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[2]" + Reset,
			TextMain + "Debug Logging Mode" + Reset,
			dbgVal,
			dbgNote,
		}})

		// [3] Check Updates on Startup
		chkUpdOn := cfg.GetBool("General", "check_for_updates", true)
		chkUpdVal := Bold + AccentAmber + "OFF" + Reset
		chkUpdNote := AccentAmber + "Manual check only via About [I]" + Reset
		if chkUpdOn {
			chkUpdVal = Bold + AccentGreen + "ON" + Reset
			chkUpdNote = TextMuted + "Auto-check GitHub Releases (Recommended)" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[3]" + Reset,
			TextMain + "Check Updates on Startup" + Reset,
			chkUpdVal,
			chkUpdNote,
		}})

		// ── BEHAVIOR ──
		rows = append(rows, tableRow{
			IsSection:    true,
			SectionTitle: TextMuted + "Behavior" + Reset,
		})

		// [4] Instant CNL Decryption
		cnlOn := cfg.GetBool("Behavior", "instant_cnl", true)
		cnlVal := Bold + AccentAmber + "OFF" + Reset
		cnlNote := AccentAmber + "Manual link-by-link resolution only" + Reset
		if cnlOn {
			cnlVal = Bold + AccentGreen + "ON" + Reset
			cnlNote = TextMuted + "Instant Click'n'Load Decryption (Recommended)" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[4]" + Reset,
			TextMain + "Instant CNL Decryption" + Reset,
			cnlVal,
			cnlNote,
		}})

		// [5] Link Resolution Method
		invis := cfg.Get("Behavior", "resolve_mode", "invisible") == "invisible"
		resVal := Bold + AccentLavender + "SINGLE TAB" + Reset
		resNote := TextMuted + "One Dark Background Tab" + Reset
		if invis {
			resVal = Bold + AccentTeal + "INVISIBLE" + Reset
			resNote = TextMuted + "Zero-Flash In-Memory (Recommended)" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[5]" + Reset,
			TextMain + "Link Resolution Method" + Reset,
			resVal,
			resNote,
		}})

		// [6] Skip Offline / Dead Links
		skipOn := cfg.GetBool("Behavior", "skip_offline_links", false)
		skipVal := Bold + TextMain + "NO" + Reset
		skipNote := TextMuted + "Decrypts all links (Recommended)" + Reset
		if skipOn {
			skipVal = Bold + AccentAmber + "YES" + Reset
			skipNote = AccentAmber + "Skips links marked Red" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[6]" + Reset,
			TextMain + "Skip Offline / Dead Links" + Reset,
			skipVal,
			skipNote,
		}})

		// ── OUTPUT ──
		rows = append(rows, tableRow{
			IsSection:    true,
			SectionTitle: TextMuted + "Output" + Reset,
		})

		// [7] Save URLs to .txt File
		saveFileOn := cfg.GetBool("Output", "save_to_file", true)
		saveFileVal := Bold + AccentAmber + "NO" + Reset
		saveFileNote := AccentAmber + "Console & Clipboard only (No .txt)" + Reset
		if saveFileOn {
			saveFileVal = Bold + AccentGreen + "YES" + Reset
			saveFileNote = TextMuted + "Save .txt files to disk (Recommended)" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[7]" + Reset,
			TextMain + "Save URLs to .txt File" + Reset,
			saveFileVal,
			saveFileNote,
		}})

		// [8] Auto-Copy URLs to Clipboard
		clipOn := cfg.GetBool("Output", "copy_to_clipboard", false)
		clipVal := Bold + TextMain + "NO" + Reset
		clipNote := TextMuted + "Manual copy via [C] (Recommended)" + Reset
		if clipOn {
			clipVal = Bold + AccentGreen + "YES" + Reset
			clipNote = AccentAmber + "Auto-copies & overwrites Clipboard" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[8]" + Reset,
			TextMain + "Auto-Copy URLs to Clipboard" + Reset,
			clipVal,
			clipNote,
		}})

		// [9] Include Container Title in File
		titleOn := cfg.GetBool("Output", "include_container_title_in_filename", true)
		titleVal := Bold + AccentCoral + "NO" + Reset
		titleNote := AccentCoral + "Warning: Overwrites previous host file!" + Reset
		if titleOn {
			titleVal = Bold + AccentGreen + "YES" + Reset
			titleNote = TextMuted + "'<Title>_<Host>.txt' (Recommended)" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[9]" + Reset,
			TextMain + "Include Container Title in File" + Reset,
			titleVal,
			titleNote,
		}})

		// [10] Change Save Directory
		saveDir := cfg.Get("Output", "save_directory", "./decrypted_links")
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[10]" + Reset,
			TextMain + "Change Save Directory" + Reset,
			AccentTeal + saveDir + Reset,
			TextMuted + "Output folder for .txt files" + Reset,
		}})

		// ── SESSION ──
		rows = append(rows, tableRow{
			IsSection:    true,
			SectionTitle: TextMuted + "Session" + Reset,
		})

		// [11] Session Mode on New Container
		keepOn := cfg.GetBool("Session", "keep_session_across_containers", true)
		keepVal := Bold + AccentAmber + "RESET EACH" + Reset
		keepNote := AccentAmber + "Forces new Captcha on every URL" + Reset
		if keepOn {
			keepVal = Bold + AccentGreen + "KEEP ALIVE" + Reset
			keepNote = TextMuted + "Remembers solved Captchas while open" + Reset
		}
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentTeal + "[11]" + Reset,
			TextMain + "Session Mode on New Container" + Reset,
			keepVal,
			keepNote,
		}})

		totalSettings := 11

		// Render any registered settings in slots [12]..[19]
		for slot := 12; slot <= MaxSettingsSlots; slot++ {
			id := strconv.Itoa(slot)
			meta, exists := SettingsMetadata[id]
			if !exists {
				continue
			}
			totalSettings = slot
			defVal := ""
			if len(meta.Options) > 0 {
				defVal = meta.Options[0].Value
			}
			curRaw := strings.ToLower(strings.TrimSpace(cfg.Get(meta.Section, meta.Key, defVal)))
			curLabel := strings.ToUpper(curRaw)
			for _, opt := range meta.Options {
				if opt.Value == curRaw {
					curLabel = opt.Label
					break
				}
			}
			valColor := Bold + AccentGreen
			if curRaw == "false" || curRaw == "no" || curRaw == "off" {
				valColor = Bold + AccentAmber
			}
			rows = append(rows, tableRow{Cells: []string{
				fmt.Sprintf("%s[%d]%s", Bold+AccentTeal, slot, Reset),
				TextMain + meta.Title + Reset,
				valColor + curLabel + Reset,
				TextMuted + meta.Info + Reset,
			}})
		}

		rows = append(rows, tableRow{IsSection: true})
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentAmber + "[R]" + Reset,
			TextMain + "Reset All Settings" + Reset,
			"",
			TextMuted + "Restore recommended defaults" + Reset,
		}})
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentMauve + "[E]" + Reset,
			TextMain + "Edit config.ini in Notepad" + Reset,
			"",
			TextMuted + "Open raw configuration file" + Reset,
		}})
		rows = append(rows, tableRow{Cells: []string{
			Bold + AccentGreen + "[Esc]" + Reset,
			TextMain + "Back to " + parentPath + Reset,
			"",
			"",
		}})

		panelTitle := Bold + TextMain + "Application Settings" + Reset + TextMuted + " (Select a number to customize)" + Reset
		tblLines := renderTable(cols, rows, false, UIWidth-4)
		printPanel(tblLines, panelTitle, BorderSubtle, 0, 1)

		validKeys := []string{"R", "E", "B"}
		if hasBanner {
			validKeys = append(validKeys, "D")
		}
		key := waitForSingleKey(
			fmt.Sprintf("\n  %sSelect a setting [1-%d, R, E, Esc]: %s", AccentTeal, totalSettings, Reset),
			validKeys,
			totalSettings, nil, true,
		)

		if key == "ESC" || key == "B" || key == "" {
			break
		} else if key == "D" && hasBanner {
			statusBanner = ""
			continue
		} else if _, ok := SettingsMetadata[key]; ok {
			msg := chooseSettingOptionSubmenu(cfg, key, settingsPath)
			if msg != "" {
				statusBanner = msg
			}
		} else if key == "10" {
			printAppHeader(fmt.Sprintf("%s / Save Directory", settingsPath), true, "")
			absSaveDir := resolveSaveDir(cfg)
			defaultSaveDir := DefaultConfigMap["Output"]["save_directory"]
			dirTitle := Bold + TextMain + "Change Save Directory" + Reset
			dirPanel := []string{
				TextMuted + "Current Folder :" + Reset + "  " + Bold + AccentTeal + absSaveDir + Reset,
				TextMuted + "Default Folder :" + Reset + "  " + TextMain + defaultSaveDir + Reset,
				TextMuted + "Instructions   :" + Reset + "  Type or paste a new folder path and press " + Bold + AccentGreen + "Enter" + Reset + ",",
				"                  type " + Bold + AccentLavender + "R" + Reset + " to reset to default, or press " + Bold + AccentAmber + "Esc" + Reset + " to cancel.",
			}
			printPanel(dirPanel, dirTitle, BorderSubtle, 1, 2)
			newDir, ok := readTextWithEsc(fmt.Sprintf("\n  %sNew folder path (or R to reset, Esc to cancel): %s", AccentTeal, Reset))
			if ok && strings.EqualFold(newDir, "R") {
				cfg.Set("Output", "save_directory", defaultSaveDir)
				writeCleanConfigFile(cfg)
				statusBanner = fmt.Sprintf("%s✓ Reset 'Save Directory' to recommended default (%s)%s",
					AccentGreen, Bold+TextMain+defaultSaveDir+Reset+AccentGreen, Reset)
			} else if ok && newDir != "" {
				cfg.Set("Output", "save_directory", newDir)
				writeCleanConfigFile(cfg)
				statusBanner = fmt.Sprintf("%s✓ Save directory updated to:%s %s%s%s", AccentGreen, Reset, Bold+TextMain, newDir, Reset)
			} else {
				statusBanner = TextMuted + "Save directory change cancelled." + Reset
			}
		} else if key == "R" {
			printAppHeader(fmt.Sprintf("%s / Reset Defaults", settingsPath), true, "")
			confirm := waitForSingleKey(
				fmt.Sprintf("\n  %sReset ALL settings to recommended defaults? [Y / N / Esc]: %s", AccentAmber, Reset),
				[]string{"Y", "N", "B"},
				0, nil, true,
			)
			if confirm == "Y" {
				newCfg := resetConfigToDefaults()
				for sec, kv := range newCfg.data {
					for k, v := range kv {
						cfg.Set(sec, k, v)
					}
				}
				statusBanner = AccentGreen + "✓ All settings restored to recommended defaults!" + Reset
			}
		} else if key == "E" {
			writeCleanConfigFile(cfg)
			if runtime.GOOS == "windows" {
				_ = exec.Command("notepad.exe", ConfigPath).Start()
			}
			fmt.Printf("\n  %sPress Enter after saving config.ini in Notepad...%s", AccentAmber, Reset)
			_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
			validated := validateAndLoadConfig()
			for sec, kv := range validated.data {
				for k, v := range kv {
					cfg.Set(sec, k, v)
				}
			}
			statusBanner = AccentGreen + "✓ Reloaded & validated config.ini from Notepad!" + Reset
		} else {
			statusBanner = fmt.Sprintf("%s! Invalid setting [%s]. Please select a setting between [1] and [%d].%s",
				AccentAmber, key, totalSettings, Reset)
		}
	}
}

// ==============================================================================
// BROWSER SCRIPTS & SESSION ENGINE (GO-ROD NATIVE CDP)
// ==============================================================================

const AntiAdInitScript = `
(() => {
    const applyDarkBg = () => {
        if (document.documentElement && (!location.href || location.href === 'about:blank')) {
            document.documentElement.style.backgroundColor = '#0d0f14';
            if (document.body) document.body.style.backgroundColor = '#0d0f14';
        }
    };
    applyDarkBg();

    window.__ALLOW_POPUPS__ = false;
    window.__CAPTURED_LINK_URL__ = null;

    const origOpen = window.open;
    window.open = function(url, target, features) {
        if (window.__CAPTURE_MODE__) {
            window.__CAPTURED_LINK_URL__ = url;
            return null;
        }
        if (!window.__ALLOW_POPUPS__) {
            return null;
        }
        return origOpen.call(window, url, target, features);
    };

    const cleanAds = () => {
        applyDarkBg();
        document.querySelectorAll('#ddownload-rect, [id*="-rect"], [class*="sponsor"]').forEach(el => {
            el.remove();
        });

        document.querySelectorAll('*').forEach(el => {
            if (el.shadowRoot) {
                if (el.shadowRoot.querySelector('.rc-link, .rc-ad, a[href*="/Link/"]')) {
                    el.remove();
                }
            }
        });

        const isCaptchaPage = !!document.querySelector('form#cform, .protection');
        if (isCaptchaPage && !document.querySelector('table tbody tr td.status')) {
            document.querySelectorAll('a[href*="/Link/"], a[target="_blank"]').forEach(a => {
                if (!a.href.includes('cutcaptcha')) {
                    a.remove();
                }
            });
        }
    };

    document.addEventListener('DOMContentLoaded', () => {
        cleanAds();
        const obs = new MutationObserver(cleanAds);
        obs.observe(document.documentElement, { childList: true, subtree: true });
    });
    setInterval(cleanAds, 200);
})();
`

type CNLPayload struct {
	KeyHex     string `json:"key_hex"`
	CryptedB64 string `json:"crypted_b64"`
}

type TextOnlyRow struct {
	Filename string `json:"filename"`
	Host     string `json:"host"`
	Size     string `json:"size"`
	IsOnline bool   `json:"is_online"`
}

type RowInfo struct {
	Index            int    `json:"index"`
	RowID            string `json:"rowid"`
	Filename         string `json:"filename"`
	Host             string `json:"host"`
	Size             string `json:"size"`
	IsOnline         bool   `json:"is_online"`
	HasValidRealFile bool   `json:"has_valid_real_file"`
	DirectLink       string `json:"direct_link"`
}

type ContainerInfo struct {
	Title        string        `json:"title"`
	Rows         []RowInfo     `json:"rows"`
	TextOnlyRows []TextOnlyRow `json:"text_only_rows"`
	CNLPayloads  []CNLPayload  `json:"cnl_payloads"`
}

type SessionHolder struct {
	mu            sync.Mutex
	Launcher      *launcher.Launcher
	ProfileDir    string
	Browser       *rod.Browser
	KeepalivePage *rod.Page
	BrowserName   string
	Phase         string
	CaptureLinkCh chan string
	UserAgent     string
}

func (s *SessionHolder) SetPhase(phase string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Phase = phase
}

func (s *SessionHolder) GetPhase() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.Phase
}

func (s *SessionHolder) SetCaptureChan(ch chan string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.CaptureLinkCh = ch
}

func (s *SessionHolder) EmitCapturedLink(u string) {
	s.mu.Lock()
	ch := s.CaptureLinkCh
	s.mu.Unlock()
	if ch != nil {
		select {
		case ch <- u:
		default:
		}
	}
}

func safeClosePage(p *rod.Page) {
	if p == nil {
		return
	}
	defer func() { _ = recover() }()
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	_ = p.Context(ctx).Close()
}

func isBrowserProcessName(exeName string) bool {
	name := strings.ToLower(strings.TrimSpace(exeName))
	return name == "chrome.exe" || name == "msedge.exe" || name == "brave.exe" || name == "chromium.exe"
}

func killProcessTreeNative(rootPID int) {
	if runtime.GOOS != "windows" || rootPID <= 0 {
		return
	}
	snapshot, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil || snapshot == syscall.InvalidHandle {
		return
	}
	defer syscall.CloseHandle(snapshot)

	childrenMap := make(map[uint32][]uint32)
	procNames := make(map[uint32]string)

	var pe syscall.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := syscall.Process32First(snapshot, &pe); err == nil {
		for {
			exeName := syscall.UTF16ToString(pe.ExeFile[:])
			procNames[pe.ProcessID] = exeName
			childrenMap[pe.ParentProcessID] = append(childrenMap[pe.ParentProcessID], pe.ProcessID)
			if err := syscall.Process32Next(snapshot, &pe); err != nil {
				break
			}
		}
	}

	if rootName, exists := procNames[uint32(rootPID)]; exists {
		if !isBrowserProcessName(rootName) {
			return
		}
	}

	var toKill []uint32
	queue := []uint32{uint32(rootPID)}
	visited := make(map[uint32]bool)
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if visited[curr] {
			continue
		}
		visited[curr] = true
		if name, ok := procNames[curr]; ok && isBrowserProcessName(name) {
			toKill = append(toKill, curr)
		}
		for _, child := range childrenMap[curr] {
			if !visited[child] {
				queue = append(queue, child)
			}
		}
	}

	for i := len(toKill) - 1; i >= 0; i-- {
		if p, err := os.FindProcess(int(toKill[i])); err == nil {
			_ = p.Kill()
		}
	}
}

func cleanStaleProfileLocks(profileDir string) {
	if profileDir == "" {
		return
	}
	pidFile := filepath.Join(profileDir, ".browser.pid")
	if rawPID, err := os.ReadFile(pidFile); err == nil {
		if pid, err := strconv.Atoi(strings.TrimSpace(string(rawPID))); err == nil && pid > 0 {
			killProcessTreeNative(pid)
		}
		_ = os.Remove(pidFile)
	}
	for _, lockName := range []string{"lockfile", "SingletonLock", "SingletonCookie", "SingletonSocket"} {
		_ = os.Remove(filepath.Join(profileDir, lockName))
	}
}

func safeCloseBrowser(s *SessionHolder) {
	if s == nil {
		return
	}
	s.mu.Lock()
	b := s.Browser
	l := s.Launcher
	profDir := s.ProfileDir
	s.Browser = nil
	s.Launcher = nil
	s.KeepalivePage = nil
	s.mu.Unlock()

	if b != nil {
		func() {
			defer func() { _ = recover() }()
			ctx, cancel := context.WithTimeout(context.Background(), 1000*time.Millisecond)
			defer cancel()
			_ = proto.BrowserClose{}.Call(b.Context(ctx))
			_ = b.Context(ctx).Close()
		}()
	}

	if l != nil {
		if pid := l.PID(); pid > 0 {
			killProcessTreeNative(pid)
		}
		func() {
			defer func() { _ = recover() }()
			l.Kill()
		}()
	}

	time.Sleep(150 * time.Millisecond)
	cleanStaleProfileLocks(profDir)
}

func isBrowserAlive(s *SessionHolder) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	b := s.Browser
	s.mu.Unlock()
	if b == nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
	defer cancel()
	pages, err := b.Context(ctx).Pages()
	return err == nil && len(pages) > 0
}

func isPageClosed(b *rod.Browser, p *rod.Page) bool {
	if b == nil || p == nil {
		return true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
	defer cancel()
	pages, err := b.Context(ctx).Pages()
	if err != nil {
		return true
	}
	for _, pg := range pages {
		if pg.TargetID == p.TargetID {
			return false
		}
	}
	return true
}

func attachInitScriptToPage(p *rod.Page) {
	if p == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _ = proto.PageAddScriptToEvaluateOnNewDocument{Source: AntiAdInitScript}.Call(p.Context(ctx))
}

func ensureBrowserSession(session *SessionHolder, cfg *AppConfig) (*rod.Browser, *rod.Page, error) {
	desiredBrowser := strings.ToLower(strings.TrimSpace(cfg.Get("General", "browser", "chrome")))
	if !isBrowserInstalled(desiredBrowser) {
		fallbackB := getFirstInstalledBrowser()
		if isBrowserInstalled(fallbackB) {
			logMsg(fmt.Sprintf("%s is not installed on this PC; falling back to %s...", getBrowserLabel(desiredBrowser), getBrowserLabel(fallbackB)), "WARN", cfg)
			desiredBrowser = fallbackB
			cfg.Set("General", "browser", desiredBrowser)
			writeCleanConfigFile(cfg)
		}
	}

	keepSess := cfg.GetBool("Session", "keep_session_across_containers", true)

	if isBrowserAlive(session) && session.BrowserName != desiredBrowser {
		safeCloseBrowser(session)
	}

	if !isBrowserAlive(session) {
		exePath := findInstalledBrowserPath(desiredBrowser)
		if exePath == "" {
			return nil, nil, errors.New("no compatible browser (Chrome, Edge, Brave, Chromium) found on this PC")
		}

		profileDir := resolveProfileDir()

		logMsg(fmt.Sprintf("Launching %s (%s)...", getBrowserLabel(desiredBrowser), exePath), "INFO", cfg)

		newLauncher := func() *launcher.Launcher {
			return launcher.New().
				Leakless(false).
				Bin(exePath).
				UserDataDir(profileDir).
				Headless(false).
				Delete("no-sandbox").
				Delete("enable-automation").
				Set("disable-blink-features", "AutomationControlled").
				Set("disable-background-mode").
				Set("disable-backgrounding-occluded-windows").
				Set("no-first-run").
				Set("no-default-browser-check").
				Set("start-maximized")
		}

		cleanStaleProfileLocks(profileDir)

		l := newLauncher()
		controlURL, err := l.Launch()
		if err != nil {
			logMsg("Waiting for previous browser session to finish closing and retrying...", "INFO", cfg)
			cleanStaleProfileLocks(profileDir)
			time.Sleep(600 * time.Millisecond)
			l = newLauncher()
			controlURL, err = l.Launch()
			if err != nil {
				return nil, nil, err
			}
		}

		if pid := l.PID(); pid > 0 {
			_ = os.MkdirAll(profileDir, 0755)
			_ = os.WriteFile(filepath.Join(profileDir, ".browser.pid"), []byte(strconv.Itoa(pid)), 0644)
		}

		b := rod.New().ControlURL(controlURL).NoDefaultDevice()
		if err := b.Connect(); err != nil {
			return nil, nil, err
		}

		pages, _ := b.Pages()
		var keepalive *rod.Page
		if len(pages) > 0 {
			keepalive = pages[0]
		} else {
			keepalive, err = b.Page(proto.TargetCreateTarget{URL: "about:blank"})
			if err != nil {
				return nil, nil, err
			}
		}
		attachInitScriptToPage(keepalive)
		_ = keepalive.Navigate("about:blank")
		_, _ = keepalive.Eval(`() => {
			document.title = 'Keep-Alive (Do Not Close)';
			if (document.documentElement) document.documentElement.style.backgroundColor = '#0d0f14';
		}`)

		if uaRes, err := keepalive.Eval(`() => navigator.userAgent`); err == nil {
			session.UserAgent = uaRes.Value.Str()
		}

		waitTargetCreated := b.EachEvent(func(e *proto.TargetTargetCreated) {
			if e.TargetInfo.Type == proto.TargetTargetInfoTypePage {
				go func(targetID proto.TargetTargetID) {
					if pg, err := b.PageFromTarget(targetID); err == nil {
						attachInitScriptToPage(pg)
					}
				}(e.TargetInfo.TargetID)
			}
		})
		go waitTargetCreated()

		router := b.HijackRequests()
		adKeywords := []string{
			"popads", "propeller", "adsterra", "exoclick", "doubleclick",
			"syndication", "ddownload.com/pricing", "werbemanager", "0pixel.php",
			"this-is-not-tracking.php", "bla3.php", "meh.php", "muh2.php",
		}

		_ = router.Add("*", "", func(h *rod.Hijack) {
			reqURL := h.Request.URL().String()
			urlLower := strings.ToLower(reqURL)

			for _, kw := range adKeywords {
				if strings.Contains(urlLower, kw) {
					h.Response.Fail(proto.NetworkErrorReasonBlockedByClient)
					return
				}
			}

			phase := session.GetPhase()

			if strings.Contains(urlLower, "/link/") {
				session.EmitCapturedLink(reqURL)
			}

			switch phase {
			case "LOAD_CONTAINER":
				if strings.Contains(urlLower, "/link/") || strings.Contains(urlLower, "/go/") {
					h.Response.Fail(proto.NetworkErrorReasonBlockedByClient)
					return
				}
				if h.Request.Type() == proto.NetworkResourceTypeDocument {
					parsed, err := url.Parse(urlLower)
					if err == nil && parsed.Host != "" {
						host := parsed.Host
						if !strings.Contains(host, "filecrypt.") &&
							!strings.Contains(host, "cutcaptcha.") &&
							!strings.Contains(host, "cloudflare.") {
							h.Response.Fail(proto.NetworkErrorReasonBlockedByClient)
							return
						}
					}
				}

			case "HARVEST_LINKS":
				if h.Request.Type() == proto.NetworkResourceTypeDocument {
					if strings.Contains(urlLower, "/link/") || strings.Contains(urlLower, "/go/") || strings.Contains(urlLower, "/container/") {
						h.Response.SetHeader("Content-Type", "text/plain")
						h.Response.Payload().ResponseCode = 204
						return
					}
				}
			}

			h.ContinueRequest(&proto.FetchContinueRequest{})
		})
		go router.Run()

		session.mu.Lock()
		session.Launcher = l
		session.ProfileDir = profileDir
		session.Browser = b
		session.KeepalivePage = keepalive
		session.BrowserName = desiredBrowser
		session.mu.Unlock()
	} else {
		if !keepSess {
			logMsg("Resetting session cookies for new container per Settings...", "INFO", cfg)
			_ = session.Browser.SetCookies(nil)
		} else {
			logMsg("Re-using active browser session (solved Captchas stay remembered!)...", "INFO", cfg)
		}
	}

	return session.Browser, session.KeepalivePage, nil
}

// ==============================================================================
// NATIVE GO AES-128-CBC CLICK'N'LOAD (CNL) DECRYPTION & MATCHING ENGINE
// ==============================================================================

func decryptCNLPayloadNative(keyHex, cryptedB64 string) ([]string, error) {
	keyHex = strings.TrimSpace(keyHex)
	cryptedB64 = strings.TrimSpace(cryptedB64)
	if len(keyHex) != 32 || cryptedB64 == "" {
		return nil, errors.New("invalid CNL key or ciphertext")
	}

	keyBytes, err := hex.DecodeString(keyHex)
	if err != nil || len(keyBytes) != 16 {
		return nil, fmt.Errorf("invalid 32-char hex CNL key: %w", err)
	}

	// Clean any whitespace inside base64 payload
	cleanB64 := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, cryptedB64)

	cipherBytes, err := base64.StdEncoding.DecodeString(cleanB64)
	if err != nil {
		// Try RawStdEncoding if unpadded
		cipherBytes, err = base64.RawStdEncoding.DecodeString(cleanB64)
		if err != nil {
			return nil, fmt.Errorf("invalid base64 CNL payload: %w", err)
		}
	}

	if len(cipherBytes) == 0 || len(cipherBytes)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("CNL ciphertext length (%d) is not a multiple of AES block size", len(cipherBytes))
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return nil, err
	}

	plainBytes := make([]byte, len(cipherBytes))
	// Standard JDownloader / Filecrypt CNL2 uses keyBytes as both the AES-128 key and the 16-byte IV
	mode := cipher.NewCBCDecrypter(block, keyBytes)
	mode.CryptBlocks(plainBytes, cipherBytes)

	// Strip PKCS#7 padding or trailing null/control bytes
	plainBytes = bytes.TrimRightFunc(plainBytes, func(r rune) bool {
		return r == 0 || (r < 0x20 && r != '\n' && r != '\r' && r != '\t')
	})

	rawText := string(plainBytes)
	var urls []string
	for _, line := range strings.Split(rawText, "\n") {
		u := strings.TrimSpace(line)
		// Strip any leading/trailing control characters that might remain on the last line
		u = strings.TrimFunc(u, func(r rune) bool {
			return r < 0x20
		})
		if strings.HasPrefix(strings.ToLower(u), "http://") || strings.HasPrefix(strings.ToLower(u), "https://") {
			urls = append(urls, u)
		}
	}

	if len(urls) == 0 {
		return nil, errors.New("no valid http/https URLs found after CNL AES decryption")
	}
	return urls, nil
}

// normalizeHostDomain canonicalizes common filehost domain aliases and strips www. / subdomains
// so CNL URL domains match Filecrypt's table host labels reliably.
func normalizeHostDomain(rawHost string) string {
	h := strings.ToLower(strings.TrimSpace(rawHost))
	if idx := strings.Index(h, ":"); idx != -1 {
		h = h[:idx]
	}
	h = strings.TrimPrefix(h, "www.")

	// Well-known filehost shortener / alias domains used on Filecrypt
	switch {
	case h == "rg.to" || strings.HasSuffix(h, ".rg.to") || strings.HasSuffix(h, ".rapidgator.net") || strings.HasSuffix(h, ".rapidgator.asia"):
		return "rapidgator.net"
	case h == "ddl.to" || strings.HasSuffix(h, ".ddl.to") || h == "ddownload.com" || strings.HasSuffix(h, ".ddownload.com"):
		return "ddownload.com"
	case h == "mega.co.nz" || strings.HasSuffix(h, ".mega.co.nz") || h == "mega.nz" || strings.HasSuffix(h, ".mega.nz"):
		return "mega.nz"
	case strings.HasSuffix(h, ".1fichier.com") || h == "1fichier.com":
		return "1fichier.com"
	case strings.HasSuffix(h, ".pixeldrain.com") || h == "pixeldrain.com" || h == "pixeldrain.net":
		return "pixeldrain.com"
	case strings.HasSuffix(h, ".katfile.com") || h == "katfile.com":
		return "katfile.com"
	case strings.HasSuffix(h, ".nitroflare.com") || h == "nitroflare.com" || h == "nitro.download":
		return "nitroflare.com"
	case strings.HasSuffix(h, ".turbobit.net") || h == "turbobit.net" || h == "turb.to" || h == "tbit.to":
		return "turbobit.net"
	case strings.HasSuffix(h, ".hitfile.net") || h == "hitfile.net" || h == "hil.to":
		return "hitfile.net"
	case strings.HasSuffix(h, ".gofile.io") || h == "gofile.io":
		return "gofile.io"
	case strings.HasSuffix(h, ".mediafire.com") || h == "mediafire.com":
		return "mediafire.com"
	case strings.HasSuffix(h, ".krakenfiles.com") || h == "krakenfiles.com":
		return "krakenfiles.com"
	case strings.HasSuffix(h, ".4shared.com") || h == "4shared.com":
		return "4shared.com"
	case strings.HasSuffix(h, ".send.cm") || h == "send.cm" || h == "send.now":
		return "send.cm"
	case strings.HasSuffix(h, ".dailyuploads.net") || h == "dailyuploads.net":
		return "dailyuploads.net"
	case strings.HasSuffix(h, ".clicknupload.click") || strings.HasSuffix(h, ".clicknupload.to") || strings.HasSuffix(h, ".clicknupload.cc") || strings.HasPrefix(h, "clicknupload."):
		return "clicknupload"
	case strings.HasSuffix(h, ".fikper.com") || h == "fikper.com":
		return "fikper.com"
	case strings.HasSuffix(h, ".keep2share.cc") || h == "k2s.cc" || strings.HasSuffix(h, ".k2s.cc") || h == "keep2share.cc":
		return "k2s.cc"
	}

	// Collapse multi-part subdomains (e.g. dl4.somehost.com -> somehost.com)
	parts := strings.Split(h, ".")
	if len(parts) > 2 {
		// Handle 2-part TLD like .co.uk or .com.br
		lastTwo := parts[len(parts)-2] + "." + parts[len(parts)-1]
		if lastTwo == "co.uk" || lastTwo == "com.br" || lastTwo == "co.jp" || lastTwo == "co.nz" {
			if len(parts) >= 3 {
				return strings.Join(parts[len(parts)-3:], ".")
			}
		}
		return strings.Join(parts[len(parts)-2:], ".")
	}
	return h
}

func extractHostFromURL(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return "unknown"
	}
	return normalizeHostDomain(u.Host)
}

func hostRootToken(h string) string {
	norm := normalizeHostDomain(h)
	if idx := strings.Index(norm, "."); idx != -1 {
		return norm[:idx]
	}
	return norm
}

func extractFilenameFromURL(rawURL string, indexNum int, hostName string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err == nil {
		// Check query parameters first if any (e.g. ?file=...)
		for _, qk := range []string{"filename", "file", "name", "f"} {
			if val := strings.TrimSpace(u.Query().Get(qk)); val != "" && strings.Contains(val, ".") {
				if decoded, err := url.QueryUnescape(val); err == nil {
					return decoded
				}
				return val
			}
		}

		// Check URL path segments from right to left for a meaningful filename
		segments := strings.Split(strings.Trim(u.Path, "/"), "/")
		for i := len(segments) - 1; i >= 0; i-- {
			seg := strings.TrimSpace(segments[i])
			if seg == "" || strings.EqualFold(seg, "file") || strings.EqualFold(seg, "f") || strings.EqualFold(seg, "d") || strings.EqualFold(seg, "download") {
				continue
			}
			if decoded, err := url.QueryUnescape(seg); err == nil && decoded != "" {
				seg = decoded
			}
			seg = strings.TrimSuffix(seg, ".html")
			seg = strings.TrimSuffix(seg, ".htm")
			// If segment has a file extension or is descriptive, use it
			if strings.Contains(seg, ".") && len(seg) >= 5 {
				return seg
			}
		}
	}
	return fmt.Sprintf("CNL_Link_%02d (%s)", indexNum, hostName)
}

// decryptAllContainerCNLPayloads decrypts every CNL payload found on the page in order,
// deduplicating identical payload batches while preserving duplicate lines within a batch
// so row counts always stay aligned 1-to-1 with the container table.
func decryptAllContainerCNLPayloads(payloads []CNLPayload, cfg *AppConfig) ([][]string, []string) {
	var perPayload [][]string
	var allURLs []string
	seenBatchSig := make(map[string]bool)

	for idx, p := range payloads {
		urls, err := decryptCNLPayloadNative(p.KeyHex, p.CryptedB64)
		if err != nil {
			logMsg(fmt.Sprintf("CNL payload #%d decryption note: %v", idx+1, err), "DEBUG", cfg)
			continue
		}
		if len(urls) == 0 {
			continue
		}
		batchSig := strings.Join(urls, "\n")
		if seenBatchSig[batchSig] {
			continue
		}
		seenBatchSig[batchSig] = true

		perPayload = append(perPayload, urls)
		allURLs = append(allURLs, urls...)
		logMsg(fmt.Sprintf("Decrypted CNL payload #%d in memory (%d URLs)", idx+1, len(urls)), "DEBUG", cfg)
	}
	return perPayload, allURLs
}

// matchCNLURLsToTableRows binds decrypted CNL URLs to table RowInfo indices (row.Index -> finalURL)
// strictly when len(cnlURLsForHost) == len(tableRowsForHost).
func matchCNLURLsToTableRows(
	hostList []string,
	hostsMap map[string][]RowInfo,
	perPayloadURLs [][]string,
	allCNLURLs []string,
	cfg *AppConfig,
) map[int]string {
	boundRowURLs := make(map[int]string)
	if len(allCNLURLs) == 0 || len(hostList) == 0 {
		return boundRowURLs
	}

	// Build a lookup from URL domain -> table host name using normalized domains & root tokens
	tableHostMatch := func(urlDomain string) string {
		normURLDom := normalizeHostDomain(urlDomain)
		urlRoot := hostRootToken(normURLDom)

		for _, th := range hostList {
			normTH := normalizeHostDomain(th)
			if normTH == normURLDom {
				return th
			}
		}
		for _, th := range hostList {
			thRoot := hostRootToken(th)
			if thRoot != "" && thRoot != "unknown" && (thRoot == urlRoot || strings.Contains(normURLDom, thRoot) || strings.Contains(strings.ToLower(th), urlRoot)) {
				return th
			}
		}
		return ""
	}

	// Group CNL URLs by their matched table host
	cnlByTableHost := make(map[string][]string)
	var unmatchedPayloads [][]string
	for _, batch := range perPayloadURLs {
		var batchUnmatched []string
		for _, u := range batch {
			dom := extractHostFromURL(u)
			matchedTH := tableHostMatch(dom)
			if matchedTH != "" {
				cnlByTableHost[matchedTH] = append(cnlByTableHost[matchedTH], u)
			} else {
				batchUnmatched = append(batchUnmatched, u)
			}
		}
		if len(batchUnmatched) > 0 {
			unmatchedPayloads = append(unmatchedPayloads, batchUnmatched)
		}
	}

	// 1. Bind any table host where the domain-matched CNL URL count strictly equals the table row count
	matchedHosts := make(map[string]bool)
	for _, th := range hostList {
		tRows := hostsMap[th]
		cURLs := cnlByTableHost[th]
		if len(tRows) > 0 && len(cURLs) == len(tRows) {
			for i, r := range tRows {
				boundRowURLs[r.Index] = cURLs[i]
			}
			matchedHosts[th] = true
			logMsg(fmt.Sprintf("Bound %d Instant CNL URLs to host [%s] (exact count match %d == %d)",
				len(cURLs), th, len(cURLs), len(tRows)), "DEBUG", cfg)
		} else if len(cURLs) > 0 {
			logMsg(fmt.Sprintf("Skipped CNL binding for host [%s]: CNL URL count (%d) != table row count (%d)",
				th, len(cURLs), len(tRows)), "DEBUG", cfg)
		}
	}

	// 2. Fallback for arbitrary/custom host names:
	//    Case A: Single host in table and len(allCNLURLs) == len(tableRows)
	if len(hostList) == 1 && !matchedHosts[hostList[0]] {
		th := hostList[0]
		tRows := hostsMap[th]
		if len(allCNLURLs) == len(tRows) {
			for i, r := range tRows {
				boundRowURLs[r.Index] = allCNLURLs[i]
			}
			matchedHosts[th] = true
			logMsg(fmt.Sprintf("Bound %d Instant CNL URLs to single container host [%s] (exact total count match)",
				len(allCNLURLs), th), "DEBUG", cfg)
		}
	}

	//    Case B: Ordered 1-to-1 match between remaining unmatched CNL payload batches and remaining
	//    unmatched table hosts when their counts match in exact order (works even if 2 custom mirrors
	//    both have 12 episodes!).
	if len(unmatchedPayloads) > 0 {
		var remainingHosts []string
		for _, th := range hostList {
			if !matchedHosts[th] && len(cnlByTableHost[th]) == 0 {
				remainingHosts = append(remainingHosts, th)
			}
		}

		if len(unmatchedPayloads) == len(remainingHosts) {
			allCountsMatchInOrder := true
			for i, th := range remainingHosts {
				if len(hostsMap[th]) != len(unmatchedPayloads[i]) {
					allCountsMatchInOrder = false
					break
				}
			}
			if allCountsMatchInOrder {
				for i, th := range remainingHosts {
					tRows := hostsMap[th]
					batch := unmatchedPayloads[i]
					for rIdx, r := range tRows {
						boundRowURLs[r.Index] = batch[rIdx]
					}
					matchedHosts[th] = true
					logMsg(fmt.Sprintf("Bound %d Instant CNL URLs to host [%s] (ordered 1-to-1 payload count match)",
						len(batch), th), "DEBUG", cfg)
				}
			}
		}

		// Case C: Unique count match for any still-unmatched payload batch
		for _, payloadBatch := range unmatchedPayloads {
			var candidateHosts []string
			for _, th := range hostList {
				if !matchedHosts[th] && len(cnlByTableHost[th]) == 0 && len(hostsMap[th]) == len(payloadBatch) {
					candidateHosts = append(candidateHosts, th)
				}
			}
			if len(candidateHosts) == 1 {
				th := candidateHosts[0]
				tRows := hostsMap[th]
				for i, r := range tRows {
					boundRowURLs[r.Index] = payloadBatch[i]
				}
				matchedHosts[th] = true
				logMsg(fmt.Sprintf("Bound %d Instant CNL URLs from payload to host [%s] (unique exact row count match)",
					len(payloadBatch), th), "DEBUG", cfg)
			}
		}
	}

	return boundRowURLs
}

// buildRowsFromCNLOnly constructs virtual RowInfo entries when a container has 0 downloadable
// table rows (CNL-only container) so Host Selection and [L] Select Specific Links work normally.
func buildRowsFromCNLOnly(allCNLURLs []string, textOnlyRows []TextOnlyRow, cfg *AppConfig) []RowInfo {
	var rows []RowInfo
	useTextRows := len(textOnlyRows) == len(allCNLURLs)

	for idx, u := range allCNLURLs {
		hostName := extractHostFromURL(u)
		filename := extractFilenameFromURL(u, idx+1, hostName)
		size := "CNL"
		isOnline := true

		if useTextRows {
			tr := textOnlyRows[idx]
			if tr.Filename != "" && tr.Filename != "unknown" && tr.Filename != "undefined" {
				filename = tr.Filename
			}
			if tr.Host != "" && tr.Host != "unknown" {
				hostName = tr.Host
			}
			if tr.Size != "" && tr.Size != "unknown" {
				size = tr.Size
			}
			isOnline = tr.IsOnline
		}

		rows = append(rows, RowInfo{
			Index:            idx,
			RowID:            fmt.Sprintf("cnl_%d", idx),
			Filename:         filename,
			Host:             hostName,
			Size:             size,
			IsOnline:         isOnline,
			HasValidRealFile: true,
		})
	}

	logMsg(fmt.Sprintf("Constructed %d virtual download rows from Click'n'Load (CNL-only container)", len(rows)), "INFO", cfg)
	return rows
}

// ==============================================================================
// CONTAINER EXTRACTION & LINK RESOLUTION
// ==============================================================================

const FreezeAndExtractJS = `() => {
    let highestId = window.setTimeout(() => {}, 0);
    for (let i = 0; i <= highestId; i++) {
        window.clearTimeout(i);
        window.clearInterval(i);
    }
    window.setTimeout = function() { return 0; };
    window.setInterval = function() { return 0; };

    const h2 = document.querySelector('.container h2, .box h2, h2');
    const containerTitle = h2 ? h2.innerText.trim() : 'container';

    const rows = Array.from(document.querySelectorAll('table tbody tr'));
    const parsed = [];
    const textOnlyRows = [];

    rows.forEach((tr, idx) => {
        tr.setAttribute('data-pw-index', idx);

        const titleTd = tr.querySelector('td[title]');
        let filename = titleTd ? titleTd.getAttribute('title').trim() : 'unknown';

        let host = 'unknown';
        if (titleTd) {
            const hostSpan = titleTd.querySelector('span, a');
            if (hostSpan && hostSpan.innerText.trim()) {
                host = hostSpan.innerText.trim().toLowerCase();
            } else {
                const lines = titleTd.innerText.split('\n').map(s => s.trim()).filter(Boolean);
                if (lines.length > 1) host = lines[lines.length - 1].toLowerCase();
            }
        }

        const tds = Array.from(tr.querySelectorAll('td'));
        let size = 'unknown';
        for (const td of tds) {
            const txt = td.innerText.trim();
            if (/^\d+(\.\d+)?\s*(KB|MB|GB|TB|B|Bytes)$/i.test(txt)) {
                size = txt;
                break;
            }
        }

        const statusTd = tr.querySelector('td.status');
        let hasExplicitOfflineIcon = false;
        if (statusTd) {
            if (statusTd.querySelector('i.offline, .offline, [class*="offline"], [title*="offline" i], .status_2')) {
                hasExplicitOfflineIcon = true;
            } else if (/\boffline\b/i.test(statusTd.className)) {
                hasExplicitOfflineIcon = true;
            }
        }

        let isTinyDeadPlaceholder = (
            filename === 'undefined' ||
            filename === 'unknown' ||
            /^\d+\s*(b|bytes)$/i.test(size)
        );
        let hasValidRealFile = (
            !isTinyDeadPlaceholder &&
            /^\d+(\.\d+)?\s*(KB|MB|GB|TB)$/i.test(size)
        );

        let isOnline = !(hasExplicitOfflineIcon || isTinyDeadPlaceholder);

        const btn = tr.querySelector('button, a.download, td:last-child a, td:last-child button');
        if (btn) {
            btn.setAttribute('data-pw-btn', idx);

            let directLink = "";
            const allEls = [tr, btn, ...Array.from(tr.querySelectorAll('*'))];
            for (const el of allEls) {
                if (!el.attributes) continue;
                for (const attr of Array.from(el.attributes)) {
                    const val = attr.value || '';
                    const match = val.match(/(?:https?:\/\/[^'"\s]+)?\/Link\/[A-Za-z0-9]+\.html/i);
                    if (match) {
                        directLink = match[0];
                        break;
                    }
                }
                if (directLink) break;
            }

            parsed.push({
                index: idx,
                rowid: tr.getAttribute('data-rowid') || '',
                filename: filename,
                host: host,
                size: size,
                is_online: isOnline,
                has_valid_real_file: hasValidRealFile,
                direct_link: directLink
            });
        } else if (titleTd || filename !== 'unknown') {
            textOnlyRows.push({
                filename: filename,
                host: host,
                size: size,
                is_online: isOnline
            });
        }
    });

    // Extract all Click'n'Load (CNL) payloads on the page:
    // 1. All CNLPOP('...', '<32-hex-key>', '<base64-crypted>') occurrences in attributes or HTML
    // 2. All forms/containers with input[name="crypted"] + input[name="jk"]
    const cnlPayloads = [];
    const seenCNL = new Set();
    const addCNL = (k, c) => {
        if (!k || !c) return;
        const cleanK = k.trim();
        const cleanC = c.trim();
        if (!/^[0-9a-fA-F]{32}$/.test(cleanK) || !cleanC) return;
        const sig = cleanK.toLowerCase() + ':' + cleanC;
        if (seenCNL.has(sig)) return;
        seenCNL.add(sig);
        cnlPayloads.push({ key_hex: cleanK, crypted_b64: cleanC });
    };

    const cnlPopGlobalRegex = /CNLPOP\s*\(\s*['"][^'"]*['"]\s*,\s*['"]([0-9a-fA-F]{32})['"]\s*,\s*['"]([^'"]+)['"]/gi;

    document.querySelectorAll('[onclick], [onsubmit], form, button, a, script').forEach(el => {
        const sources = [
            el.getAttribute ? (el.getAttribute('onclick') || '') : '',
            el.getAttribute ? (el.getAttribute('onsubmit') || '') : '',
            el.tagName === 'SCRIPT' ? (el.textContent || '') : ''
        ];
        for (const src of sources) {
            if (!src) continue;
            let m;
            cnlPopGlobalRegex.lastIndex = 0;
            while ((m = cnlPopGlobalRegex.exec(src)) !== null) {
                addCNL(m[1], m[2]);
            }
        }
    });

    if (document.documentElement && document.documentElement.innerHTML) {
        const html = document.documentElement.innerHTML;
        let m;
        cnlPopGlobalRegex.lastIndex = 0;
        while ((m = cnlPopGlobalRegex.exec(html)) !== null) {
            addCNL(m[1], m[2]);
        }
    }

    // Standard CNL2 hidden inputs: input[name="crypted"] + input[name="jk"]
    document.querySelectorAll('form').forEach(form => {
        const cEl = form.querySelector('input[name="crypted" i]');
        const jkEl = form.querySelector('input[name="jk" i]');
        if (cEl && jkEl && cEl.value && jkEl.value) {
            const km = jkEl.value.match(/([0-9a-fA-F]{32})/);
            if (km) addCNL(km[1], cEl.value);
        }
    });

    const cInputs = Array.from(document.querySelectorAll('input[name="crypted" i]'));
    const jkInputs = Array.from(document.querySelectorAll('input[name="jk" i]'));
    for (let i = 0; i < Math.min(cInputs.length, jkInputs.length); i++) {
        const cVal = cInputs[i].value || '';
        const jkVal = jkInputs[i].value || '';
        const km = jkVal.match(/([0-9a-fA-F]{32})/);
        if (km && cVal) addCNL(km[1], cVal);
    }

    return {
        title: containerTitle,
        rows: parsed,
        text_only_rows: textOnlyRows,
        cnl_payloads: cnlPayloads
    };
}`

func freezePageAndExtractContainerInfo(page *rod.Page, cfg *AppConfig) (*ContainerInfo, error) {
	logMsg("Freezing page timers and parsing container title + table + CNL payloads...", "DEBUG", cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	res, err := page.Context(ctx).Eval(FreezeAndExtractJS)
	if err != nil {
		return nil, err
	}

	var info ContainerInfo
	if err := res.Value.Unmarshal(&info); err != nil {
		return nil, err
	}

	byHost := make(map[string][]int)
	for i, r := range info.Rows {
		byHost[r.Host] = append(byHost[r.Host], i)
	}

	for _, indices := range byHost {
		onlineCount := 0
		for _, idx := range indices {
			if info.Rows[idx].IsOnline {
				onlineCount++
			}
		}
		if len(indices) > 1 && float64(onlineCount)/float64(len(indices)) >= 0.75 {
			for _, idx := range indices {
				if !info.Rows[idx].IsOnline && info.Rows[idx].HasValidRealFile {
					info.Rows[idx].IsOnline = true
				}
			}
		}
	}

	return &info, nil
}

func resolveRelativeURL(baseStr, refStr string) string {
	baseU, err1 := url.Parse(baseStr)
	refU, err2 := url.Parse(refStr)
	if err1 != nil || err2 != nil {
		return refStr
	}
	return baseU.ResolveReference(refU).String()
}

func pageCurrentURL(p *rod.Page) string {
	if p == nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1200*time.Millisecond)
	defer cancel()
	info, err := p.Context(ctx).Info()
	if err != nil || info == nil {
		return ""
	}
	return info.URL
}

func harvestIntermediateLinkURL(
	session *SessionHolder,
	b *rod.Browser,
	mainPage *rod.Page,
	keepalivePage *rod.Page,
	row RowInfo,
	cfg *AppConfig,
) (string, error) {
	if checkCancelKeyPressed() {
		return "", ErrUserCancelled
	}
	if isPageClosed(b, mainPage) {
		return "", ErrBrowserClosed
	}

	mainURL := pageCurrentURL(mainPage)
	if row.DirectLink != "" {
		fullLink := resolveRelativeURL(mainURL, row.DirectLink)
		logMsg(fmt.Sprintf("Found direct /Link/ URL in DOM: %s", fullLink), "DEBUG", cfg)
		return fullLink, nil
	}

	session.SetPhase("HARVEST_LINKS")
	captureCh := make(chan string, 4)
	session.SetCaptureChan(captureCh)
	defer func() {
		session.SetCaptureChan(nil)
		session.SetPhase("IDLE")
	}()

	defer func() {
		if !isPageClosed(b, mainPage) {
			evalCtx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
			_, _ = mainPage.Context(evalCtx).Eval(`() => { window.__CAPTURE_MODE__ = false; }`)
			cancel()
		}
		ctxP, cancelP := context.WithTimeout(context.Background(), 1200*time.Millisecond)
		if pages, err := b.Context(ctxP).Pages(); err == nil {
			for _, pg := range pages {
				if pg.TargetID != mainPage.TargetID && pg.TargetID != keepalivePage.TargetID {
					safeClosePage(pg)
				}
			}
		}
		cancelP()
	}()

	evalCtx, evalCancel := context.WithTimeout(context.Background(), 2*time.Second)
	_, _ = mainPage.Context(evalCtx).Eval(`() => { window.__CAPTURE_MODE__ = true; window.__CAPTURED_LINK_URL__ = null; }`)
	evalCancel()

	btnSelector := fmt.Sprintf("[data-pw-btn='%d']", row.Index)
	elCtx, elCancel := context.WithTimeout(context.Background(), 3*time.Second)
	el, err := mainPage.Context(elCtx).Element(btnSelector)
	if err != nil {
		elCancel()
		logMsg(fmt.Sprintf("Could not locate button for row %d: %v", row.Index, err), "DEBUG", cfg)
		return "", nil
	}
	_ = el.ScrollIntoView()
	_, _ = el.Eval(`() => this.click()`)
	elCancel()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if checkCancelKeyPressed() {
			return "", ErrUserCancelled
		}
		if isPageClosed(b, mainPage) {
			return "", ErrBrowserClosed
		}
		select {
		case captured := <-captureCh:
			if strings.Contains(strings.ToLower(captured), "/link/") {
				full := resolveRelativeURL(mainURL, captured)
				logMsg(fmt.Sprintf("Harvested intermediate /Link/ URL: %s", full), "DEBUG", cfg)
				return full, nil
			}
		default:
		}

		pollCtx, pollCancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
		jsRes, err := mainPage.Context(pollCtx).Eval(`() => window.__CAPTURED_LINK_URL__`)
		pollCancel()
		if err == nil {
			jsCaptured := jsRes.Value.Str()
			if jsCaptured != "" && strings.Contains(strings.ToLower(jsCaptured), "/link/") {
				full := resolveRelativeURL(mainURL, jsCaptured)
				logMsg(fmt.Sprintf("Harvested intermediate /Link/ URL: %s", full), "DEBUG", cfg)
				return full, nil
			}
		}
		time.Sleep(80 * time.Millisecond)
	}

	logMsg(fmt.Sprintf("Could not harvest /Link/ URL for row %d (timeout)", row.Index), "DEBUG", cfg)
	return "", nil
}

func isExternalTarget(targetURL string) bool {
	if targetURL == "" {
		return false
	}
	lower := strings.ToLower(targetURL)
	for _, prefix := range []string{"about:", "chrome", "data:", "blob:"} {
		if strings.HasPrefix(lower, prefix) {
			return false
		}
	}
	u, err := url.Parse(targetURL)
	if err != nil || u.Host == "" {
		return false
	}
	domain := strings.ToLower(u.Host)
	for _, ig := range []string{"filecrypt.", "cutcaptcha.", "cloudflare."} {
		if strings.Contains(domain, ig) {
			return false
		}
	}
	return true
}

var (
	goLinkRegex  = regexp.MustCompile(`(?i)(?:https?://[^'"\s]+)?/Go/[A-Za-z0-9]+\.html`)
	extHrefRegex = regexp.MustCompile(`(?i)(?:location(?:\.href)?\s*=\s*|location\.replace\s*\(\s*|url\s*=\s*)['"]?(https?://[^'"\s>)]+)`)
)

func isNetworkDisconnectError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	msg := strings.ToLower(err.Error())
	for _, kw := range []string{
		"no such host",
		"wsarecv",
		"wsasend",
		"connectex",
		"network is unreachable",
		"host is unreachable",
		"network is down",
		"internet_disconnected",
		"name_not_resolved",
		"network_changed",
		"address_unreachable",
		"connection_refused",
		"connection_reset",
	} {
		if strings.Contains(msg, kw) {
			return true
		}
	}
	return false
}

func resolveLinkInvisibly(
	ctx context.Context,
	session *SessionHolder,
	b *rod.Browser,
	mainPage *rod.Page,
	linkURL string,
	cfg *AppConfig,
) (string, error) {
	invisCtx, invisCancel := context.WithTimeout(ctx, 8*time.Second)
	defer invisCancel()

	currentURL := linkURL
	referer := pageCurrentURL(mainPage)

	ckCtx, ckCancel := context.WithTimeout(invisCtx, 2*time.Second)
	cookies, err := b.Context(ckCtx).GetCookies()
	ckCancel()
	if err != nil {
		return "", err
	}

	client := &http.Client{
		Timeout:   8 * time.Second,
		Transport: sharedHTTPTransport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	var cookieParts []string
	for _, ck := range cookies {
		cookieParts = append(cookieParts, fmt.Sprintf("%s=%s", ck.Name, ck.Value))
	}
	cookieHeader := strings.Join(cookieParts, "; ")

	for hop := 0; hop < 6; hop++ {
		if invisCtx.Err() != nil {
			return "", invisCtx.Err()
		}
		logMsg(fmt.Sprintf("[Invisible Hop %d] GET %s", hop+1, currentURL), "DEBUG", cfg)

		req, err := http.NewRequestWithContext(invisCtx, "GET", currentURL, nil)
		if err != nil {
			return "", err
		}
		req.Header.Set("Referer", referer)
		if session.UserAgent != "" {
			req.Header.Set("User-Agent", session.UserAgent)
		}
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		if cookieHeader != "" && strings.Contains(strings.ToLower(req.URL.Host), "filecrypt.") {
			req.Header.Set("Cookie", cookieHeader)
		}

		resp, err := client.Do(req)
		if err != nil {
			if isNetworkDisconnectError(err) {
				return "", ErrNetworkDisconnected
			}
			return "", err
		}
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
		_ = resp.Body.Close()

		if resp.StatusCode == 301 || resp.StatusCode == 302 || resp.StatusCode == 303 || resp.StatusCode == 307 || resp.StatusCode == 308 {
			loc := resp.Header.Get("Location")
			if loc != "" {
				nextURL := resolveRelativeURL(currentURL, loc)
				logMsg(fmt.Sprintf("[Invisible Location Header] %s", nextURL), "DEBUG", cfg)
				if isExternalTarget(nextURL) {
					return nextURL, nil
				}
				referer = currentURL
				currentURL = nextURL
				continue
			}
		}

		body := string(bodyBytes)

		if goMatch := goLinkRegex.FindString(body); goMatch != "" {
			nextURL := resolveRelativeURL(currentURL, goMatch)
			logMsg(fmt.Sprintf("[Invisible Parsed /Go/ URL] %s", nextURL), "DEBUG", cfg)
			referer = currentURL
			currentURL = nextURL
			continue
		}

		if extMatch := extHrefRegex.FindStringSubmatch(body); len(extMatch) > 1 {
			candidate := extMatch[1]
			if isExternalTarget(candidate) {
				return candidate, nil
			}
		}

		break
	}

	return "", nil
}

func formatResolvedItemMarkup(indexNum, totalNum int, filename, finalURL string, success bool) string {
	idxStr := fmt.Sprintf("%s[%02d/%02d]%s", AccentTeal, indexNum, totalNum, Reset)
	col := AccentCoral
	if success {
		col = AccentGreen
	}
	return fmt.Sprintf("  %s %s%s%s\n         %s╰──›%s %s%s%s",
		idxStr, TextMain, filename, Reset,
		TextMuted, Reset,
		Bold+col, finalURL, Reset)
}

func printResolvedItem(indexNum, totalNum int, filename, finalURL string, success bool) {
	fmt.Println(formatResolvedItemMarkup(indexNum, totalNum, filename, finalURL, success))
}

func printResolvingItemHeader(indexNum, totalNum int, filename string) {
	idxStr := fmt.Sprintf("%s[%02d/%02d]%s", AccentTeal, indexNum, totalNum, Reset)
	fmt.Printf("  %s %s%s%s\n", idxStr, TextMain, filename, Reset)
}

func renderResolvingItemSpinnerLine(elapsed time.Duration, maxDur time.Duration, frameIdx int) {
	const barWidth = 20
	sec := int(elapsed.Seconds())
	maxSec := int(maxDur.Seconds())
	if maxSec <= 0 {
		maxSec = 20
	}
	if sec > maxSec {
		sec = maxSec
	}
	filled := int((elapsed.Milliseconds() * int64(barWidth)) / maxDur.Milliseconds())
	if filled < 1 && elapsed > 0 {
		filled = 1
	}
	if filled > barWidth {
		filled = barWidth
	}
	spin := AccentTeal + spinnerFrames[frameIdx%len(spinnerFrames)] + Reset
	bar := AccentTeal + strings.Repeat("━", filled) + Reset + BorderSubtle + strings.Repeat("─", barWidth-filled) + Reset
	fmt.Printf("\r\x1b[2K         %s╰──›%s %s %sStep 2/2 (Resolving Link)%s %s %s(%ds / %ds)%s",
		TextMuted, Reset,
		spin,
		TextMuted, Reset,
		bar,
		TextMuted, sec, maxSec, Reset)
}

func finishResolvingItemLine(indexNum, totalNum int, filename, finalURL string, success bool, liveLineActive bool) {
	if !liveLineActive {
		printResolvedItem(indexNum, totalNum, filename, finalURL, success)
		return
	}
	col := AccentCoral
	if success {
		col = AccentGreen
	}
	fmt.Printf("\r\x1b[2K         %s╰──›%s %s%s%s\n",
		TextMuted, Reset,
		Bold+col, finalURL, Reset)
}

func clearResolvingItemLineIfActive(liveLineActive bool) {
	if liveLineActive {
		fmt.Print("\r\x1b[2K")
	}
}

type WorkerHolder struct {
	Page *rod.Page
}

func resolveLinkSmart(
	session *SessionHolder,
	b *rod.Browser,
	mainPage *rod.Page,
	workerHolder *WorkerHolder,
	linkURL string,
	filename string,
	indexNum int,
	totalNum int,
	cfg *AppConfig,
) (string, error) {
	if checkCancelKeyPressed() {
		return "", ErrUserCancelled
	}
	if isPageClosed(b, mainPage) {
		return "", ErrBrowserClosed
	}

	session.SetPhase("RESOLVE_LINKS")

	const maxResolveTimeout = 20 * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), maxResolveTimeout)
	defer cancel()

	liveSpinner := !isDebug(cfg)
	var spinnerStopCh chan struct{}
	var spinnerDoneWg sync.WaitGroup
	var spinnerStopOnce sync.Once

	stopLiveSpinner := func() {
		if liveSpinner {
			spinnerStopOnce.Do(func() {
				close(spinnerStopCh)
				spinnerDoneWg.Wait()
			})
		}
	}

	if liveSpinner {
		printResolvingItemHeader(indexNum, totalNum, filename)
		spinnerStopCh = make(chan struct{})
		spinnerDoneWg.Add(1)
		startTime := time.Now()
		renderResolvingItemSpinnerLine(0, maxResolveTimeout, 0)
		go func() {
			defer spinnerDoneWg.Done()
			ticker := time.NewTicker(80 * time.Millisecond)
			defer ticker.Stop()
			frame := 0
			for {
				select {
				case <-spinnerStopCh:
					return
				case <-ticker.C:
					frame++
					renderResolvingItemSpinnerLine(time.Since(startTime), maxResolveTimeout, frame)
				}
			}
		}()
	}
	defer stopLiveSpinner()

	var abortReason error
	var abortMu sync.Mutex
	setAbortReason := func(err error) {
		abortMu.Lock()
		if abortReason == nil {
			abortReason = err
		}
		abortMu.Unlock()
		cancel()
	}
	getAbortReason := func() error {
		abortMu.Lock()
		defer abortMu.Unlock()
		return abortReason
	}

	go func() {
		ticker := time.NewTicker(75 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if checkCancelKeyPressed() {
					setAbortReason(ErrUserCancelled)
					return
				}
				if isPageClosed(b, mainPage) {
					setAbortReason(ErrBrowserClosed)
					return
				}
			}
		}
	}()

	resolveMode := strings.ToLower(strings.TrimSpace(cfg.Get("Behavior", "resolve_mode", "invisible")))

	if resolveMode == "invisible" {
		finalURL, err := resolveLinkInvisibly(ctx, session, b, mainPage, linkURL, cfg)
		if r := getAbortReason(); r != nil {
			stopLiveSpinner()
			clearResolvingItemLineIfActive(liveSpinner)
			return "", r
		}
		if errors.Is(err, ErrNetworkDisconnected) {
			stopLiveSpinner()
			finishResolvingItemLine(indexNum, totalNum, filename, "[NETWORK ERROR - Check internet connection]", false, liveSpinner)
			return "", ErrNetworkDisconnected
		}
		if err == nil && finalURL != "" {
			if !strings.Contains(strings.ToLower(finalURL), "mega.nz") || strings.Contains(finalURL, "#") {
				stopLiveSpinner()
				finishResolvingItemLine(indexNum, totalNum, filename, finalURL, true, liveSpinner)
				return finalURL, nil
			}
			logMsg("Invisible resolver needed DOM fallback, using persistent dark background tab...", "DEBUG", cfg)
		} else if err != nil {
			logMsg(fmt.Sprintf("Invisible resolver note: %v", err), "DEBUG", cfg)
		}
	}

	if r := getAbortReason(); r != nil {
		stopLiveSpinner()
		clearResolvingItemLineIfActive(liveSpinner)
		return "", r
	}

	if workerHolder.Page == nil || isPageClosed(b, workerHolder.Page) {
		createCtx, createCancel := context.WithTimeout(ctx, 4*time.Second)
		wp, err := b.Context(createCtx).Page(proto.TargetCreateTarget{URL: "about:blank"})
		createCancel()
		if err != nil {
			if r := getAbortReason(); r != nil {
				stopLiveSpinner()
				clearResolvingItemLineIfActive(liveSpinner)
				return "", r
			}
			stopLiveSpinner()
			finishResolvingItemLine(indexNum, totalNum, filename, "[ERROR - Could not open background resolver tab]", false, liveSpinner)
			return "", nil
		}
		wp = wp.Context(context.Background())
		attachInitScriptToPage(wp)
		_ = proto.NetworkEnable{}.Call(wp.Context(ctx))
		workerHolder.Page = wp
		actCtx, actCancel := context.WithTimeout(ctx, 1*time.Second)
		_, _ = mainPage.Context(actCtx).Activate()
		actCancel()
	}

	workerPage := workerHolder.Page
	_ = proto.NetworkEnable{}.Call(workerPage.Context(ctx))

	finalCh := make(chan string, 4)
	var once sync.Once
	deliver := func(u string) {
		once.Do(func() {
			finalCh <- u
		})
	}

	waitEvents := workerPage.Context(ctx).EachEvent(
		func(e *proto.NetworkResponseReceived) {
			status := e.Response.Status
			if status == 301 || status == 302 || status == 303 || status == 307 || status == 308 {
				for k, v := range e.Response.Headers {
					if strings.EqualFold(k, "location") && v.Str() != "" {
						fullLoc := resolveRelativeURL(e.Response.URL, v.Str())
						logMsg(fmt.Sprintf("[HTTP %d Location Header] %s", status, fullLoc), "DEBUG", cfg)
						if isExternalTarget(fullLoc) {
							deliver(fullLoc)
						}
					}
				}
			}
		},
		func(e *proto.NetworkRequestWillBeSent) {
			if e.RedirectResponse != nil {
				status := e.RedirectResponse.Status
				for k, v := range e.RedirectResponse.Headers {
					if strings.EqualFold(k, "location") && v.Str() != "" {
						fullLoc := resolveRelativeURL(e.RedirectResponse.URL, v.Str())
						logMsg(fmt.Sprintf("[Redirect %d Location] %s", status, fullLoc), "DEBUG", cfg)
						if isExternalTarget(fullLoc) {
							deliver(fullLoc)
						}
					}
				}
			}
			if isExternalTarget(e.Request.URL) && e.Type == proto.NetworkResourceTypeDocument {
				deliver(e.Request.URL)
			}
		},
		func(e *proto.PageFrameNavigated) {
			if e.Frame.ParentID == "" {
				if isExternalTarget(e.Frame.URL) {
					deliver(e.Frame.URL)
				}
			}
		},
		func(e *proto.NetworkLoadingFailed) {
			if e.Type == proto.NetworkResourceTypeDocument && !e.Canceled {
				errText := strings.ToLower(e.ErrorText)
				if strings.Contains(errText, "internet_disconnected") ||
					strings.Contains(errText, "name_not_resolved") ||
					strings.Contains(errText, "network_changed") ||
					strings.Contains(errText, "address_unreachable") ||
					strings.Contains(errText, "connection_refused") {
					setAbortReason(ErrNetworkDisconnected)
				}
			}
		},
	)
	go waitEvents()

	mainReferer := pageCurrentURL(mainPage)
	actCtx, actCancel := context.WithTimeout(ctx, 1*time.Second)
	_, _ = mainPage.Context(actCtx).Activate()
	actCancel()

	go func() {
		navRes, navErr := proto.PageNavigate{
			URL:      linkURL,
			Referrer: mainReferer,
		}.Call(workerPage.Context(ctx))
		if navErr != nil && isNetworkDisconnectError(navErr) {
			setAbortReason(ErrNetworkDisconnected)
		} else if navRes != nil && navRes.ErrorText != "" && isNetworkDisconnectError(errors.New(navRes.ErrorText)) {
			setAbortReason(ErrNetworkDisconnected)
		}
	}()

	go func() {
		ticker := time.NewTicker(120 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cur := pageCurrentURL(workerPage)
				if isExternalTarget(cur) {
					deliver(cur)
					return
				}
			}
		}
	}()

	select {
	case finalURL := <-finalCh:
		if strings.Contains(strings.ToLower(finalURL), "mega.nz") && !strings.Contains(finalURL, "#") {
			for i := 0; i < 15; i++ {
				if ctx.Err() != nil {
					break
				}
				cur := pageCurrentURL(workerPage)
				if strings.Contains(cur, "#") {
					finalURL = cur
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
		}
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
		_ = proto.PageStopLoading{}.Call(workerPage.Context(stopCtx))
		stopCancel()

		stopLiveSpinner()
		finishResolvingItemLine(indexNum, totalNum, filename, finalURL, true, liveSpinner)
		return finalURL, nil

	case <-ctx.Done():
		if r := getAbortReason(); r != nil {
			if errors.Is(r, ErrNetworkDisconnected) {
				stopCtx, stopCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
				_ = proto.PageStopLoading{}.Call(workerPage.Context(stopCtx))
				stopCancel()
				stopLiveSpinner()
				finishResolvingItemLine(indexNum, totalNum, filename, "[NETWORK ERROR - Check internet connection]", false, liveSpinner)
				return "", ErrNetworkDisconnected
			}
			if workerHolder.Page != nil {
				safeClosePage(workerHolder.Page)
				workerHolder.Page = nil
			}
			stopLiveSpinner()
			clearResolvingItemLineIfActive(liveSpinner)
			return "", r
		}
		stopCtx, stopCancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_ = proto.PageStopLoading{}.Call(workerPage.Context(stopCtx))
		stopCancel()
		stopLiveSpinner()
		finishResolvingItemLine(indexNum, totalNum, filename, "[TIMEOUT - Failed to resolve within 20s]", false, liveSpinner)
		return "", nil
	}
}

func waitForTableOrCaptcha(b *rod.Browser, keepalivePage *rod.Page, cfg *AppConfig) (*rod.Page, error) {
	announcedCaptcha := false
	drainKeyboardBuffer()

	for i := 0; i < 1200; i++ {
		if checkCancelKeyPressed() {
			logMsg("Cancelled by user ([Esc] / [X]). Returning to Home...", "WARN", cfg)
			return nil, ErrUserCancelled
		}

		ctxP, cancelP := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		pages, err := b.Context(ctxP).Pages()
		cancelP()
		if err != nil || len(pages) == 0 || (len(pages) == 1 && pages[0].TargetID == keepalivePage.TargetID) {
			logMsg("Filecrypt tab was closed by user.", "WARN", cfg)
			return nil, ErrBrowserClosed
		}

		for _, p := range pages {
			if p.TargetID == keepalivePage.TargetID {
				continue
			}

			if checkCancelKeyPressed() {
				logMsg("Cancelled by user ([Esc] / [X]). Returning to Home...", "WARN", cfg)
				return nil, ErrUserCancelled
			}

			u := strings.ToLower(pageCurrentURL(p))
			if u != "" && !strings.HasPrefix(u, "about:") && !strings.HasPrefix(u, "chrome:") {
				parsed, err := url.Parse(u)
				if err == nil && parsed.Host != "" {
					domain := parsed.Host
					if !strings.Contains(domain, "filecrypt.") &&
						!strings.Contains(domain, "cutcaptcha.") &&
						!strings.Contains(domain, "cloudflare.") {
						logMsg(fmt.Sprintf("Closed hijacked Ad Tab: %s", u), "DEBUG", cfg)
						safeClosePage(p)
						continue
					}
				}
			}

			evalCtx, evalCancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
			res, err := p.Context(evalCtx).Eval(`() => {
				const tbl = document.querySelectorAll('table tbody tr td.status, table tbody tr td[title]').length;
				const cnl = document.querySelectorAll('input[name="crypted" i], [onclick*="CNLPOP" i], [onsubmit*="CNLPOP" i], button.cnl, a.cnl').length;
				const cap = document.querySelectorAll('form#cform, .protection').length ||
				            (document.body && document.body.innerText.includes('Security Check') ? 1 : 0);
				return { tbl, cnl, cap };
			}`)
			evalCancel()
			if err == nil {
				tblCount := res.Value.Get("tbl").Int()
				cnlCount := res.Value.Get("cnl").Int()
				capCount := res.Value.Get("cap").Int()

				if tblCount > 0 || (cnlCount > 0 && capCount == 0) {
					if !announcedCaptcha {
						logMsg("Active Session Cookie Detected! Captcha skipped & container loaded directly.", "SUCCESS", cfg)
					} else {
						logMsg("Captcha solved! Container links loaded.", "SUCCESS", cfg)
					}
					for w := 0; w < 8; w++ {
						if checkCancelKeyPressed() {
							return nil, ErrUserCancelled
						}
						time.Sleep(100 * time.Millisecond)
					}
					return p, nil
				}

				if !announcedCaptcha && capCount > 0 {
					setWindowTitle("Waiting for Captcha in Browser...")
					logMsg("Security Check detected! Please solve the Captcha in Browser...", "INFO", cfg)
					announcedCaptcha = true
				}
			}
		}

		for w := 0; w < 5; w++ {
			if checkCancelKeyPressed() {
				logMsg("Cancelled by user ([Esc] / [X]). Returning to Home...", "WARN", cfg)
				return nil, ErrUserCancelled
			}
			time.Sleep(100 * time.Millisecond)
		}
	}

	return nil, errors.New("timed out waiting for container table")
}

var (
	nonAlphaNumRegex      = regexp.MustCompile(`[^a-zA-Z0-9]+`)
	nonTitleCharsRegex    = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)
	containerIDFromURLReg = regexp.MustCompile(`(?i)/Container/([A-Za-z0-9]+)`)
)

type ExtractedURL struct {
	Filename string
	URL      string
}

type DisplayBatchItem struct {
	Filename string
	URL      string
	Success  bool
}

type HostBatch struct {
	Host  string
	Items []DisplayBatchItem
}

type ExtractedLinkViewItem struct {
	Host           string
	HostIndex      int
	HostTotalCount int
	Filename       string
	URL            string
	Success        bool
}

func saveHostURLs(hostName, containerTitle, containerURL string, extractedURLs []ExtractedURL, cfg *AppConfig) string {
	if len(extractedURLs) == 0 {
		return ""
	}

	if !cfg.GetBool("Output", "save_to_file", true) {
		return fmt.Sprintf("%s✓ Extracted %d URLs for [%s]%s %s(Auto-save to .txt is disabled)%s",
			Bold+AccentGreen, len(extractedURLs), hostName, Reset,
			TextMuted, Reset)
	}

	saveDir := resolveSaveDir(cfg)
	useTitle := cfg.GetBool("Output", "include_container_title_in_filename", true)

	_ = os.MkdirAll(saveDir, 0755)

	cleanHost := strings.Trim(nonAlphaNumRegex.ReplaceAllString(hostName, "_"), "_")
	var filename string
	if useTitle && containerTitle != "" {
		cleanTitle := strings.Trim(nonTitleCharsRegex.ReplaceAllString(containerTitle, "_"), "_")
		if strings.EqualFold(cleanTitle, "container") {
			if m := containerIDFromURLReg.FindStringSubmatch(containerURL); len(m) > 1 {
				cleanTitle = "container_" + m[1]
			}
		}
		if len(cleanTitle) > 60 {
			cleanTitle = cleanTitle[:60]
		}
		filename = fmt.Sprintf("%s_%s.txt", cleanTitle, cleanHost)
	} else {
		filename = fmt.Sprintf("decrypted_%s.txt", cleanHost)
	}

	outputPath := filepath.Join(saveDir, filename)

	var urlList []string
	for _, item := range extractedURLs {
		urlList = append(urlList, item.URL)
	}
	rawURLsText := strings.Join(urlList, "\n")
	_ = os.WriteFile(outputPath, []byte(rawURLsText+"\n"), 0644)

	return fmt.Sprintf("%s✓ Saved %d URLs for [%s]%s %s──›%s %s%s%s",
		Bold+AccentGreen, len(extractedURLs), hostName, Reset,
		TextMuted, Reset,
		AccentTeal, outputPath, Reset)
}

// ==============================================================================
// INLINE PROGRESS BAR (STEP 1/2 PREPARING LINKS)
// ==============================================================================

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func renderProgressBarLine(completed, total, frameIdx int) {
	if total <= 0 {
		total = 1
	}
	pct := (completed * 100) / total
	barWidth := 38
	filled := (completed * barWidth) / total
	if filled > barWidth {
		filled = barWidth
	}

	spin := AccentTeal + spinnerFrames[frameIdx%len(spinnerFrames)] + Reset
	if completed >= total {
		spin = AccentGreen + "✓" + Reset
	}

	barColor := AccentTeal
	if completed >= total {
		barColor = AccentGreen
	}

	bar := barColor + strings.Repeat("━", filled) + Reset + BorderSubtle + strings.Repeat("━", barWidth-filled) + Reset
	fmt.Printf("\r  %s   %sStep 1/2 (Preparing Links)%s %s %s%3d%%%s",
		spin, TextMain, Reset, bar, AccentTeal, pct, Reset)
}

// ==============================================================================
// INDIVIDUAL LINK SELECTION SUBMENU ([L])
// ==============================================================================

func promptIndividualLinkSelection(
	b *rod.Browser,
	activeContainerPage *rod.Page,
	containerTitle string,
	hostList []string,
	hostsMap map[string][]RowInfo,
	decryptedRowURLs map[int]string,
	failedRowMessages map[int]string,
	showCNLBadge bool,
	cfg *AppConfig,
) ([]RowInfo, bool) {
	var orderedRows []RowInfo
	for _, h := range hostList {
		orderedRows = append(orderedRows, hostsMap[h]...)
	}
	totalLinks := len(orderedRows)
	if totalLinks == 0 {
		return nil, false
	}

	const pageSize = 25
	totalPages := (totalLinks + pageSize - 1) / pageSize
	currentPage := 1
	warningMsg := ""

	for !isPageClosed(b, activeContainerPage) {
		breadcrumb := "App / Container / Select Individual Links"
		if totalPages > 1 {
			breadcrumb = fmt.Sprintf("App / Container / Select Individual Links (Page %d of %d)", currentPage, totalPages)
		}
		printAppHeader(
			breadcrumb,
			!isDebug(cfg),
			fmt.Sprintf("Select Links — %s", containerTitle),
		)

		renderContainerInfoPanel(containerTitle, totalLinks, len(hostList), "", 0, showCNLBadge)

		hasWarning := warningMsg != ""
		if hasWarning {
			printDismissiblePanel([]string{"  " + warningMsg}, "", AccentAmber, 0, 1)
		}

		const filenameColWidth = 59
		cols := []tableCol{
			{Header: "Key", Width: 6, Justify: "center", NoWrap: true},
			{Header: "Host Provider", Width: 16, Justify: "left", NoWrap: true},
			{Header: "Filename", Width: filenameColWidth, Justify: "left", NoWrap: true},
			{Header: "Status", Width: 12, Justify: "right", NoWrap: true},
		}

		startIdx := (currentPage - 1) * pageSize
		endIdx := startIdx + pageSize
		if endIdx > totalLinks {
			endIdx = totalLinks
		}

		var tblRows []tableRow
		prevHost := ""
		for idx := startIdx; idx < endIdx; idx++ {
			r := orderedRows[idx]
			linkNum := idx + 1
			if prevHost != "" && prevHost != r.Host {
				tblRows = append(tblRows, tableRow{IsSection: true})
			}
			prevHost = r.Host

			keyStr := fmt.Sprintf("%s[%d]%s", Bold+AccentTeal, linkNum, Reset)
			hostStyle := TextMain
			fileStyle := TextMain
			if !r.IsOnline {
				hostStyle = TextMuted
				fileStyle = TextMuted
			}

			fileCell := truncateMiddlePlain(r.Filename, filenameColWidth, fileStyle)

			var statusStr string
			if u, done := decryptedRowURLs[r.Index]; done && u != "" {
				statusStr = Bold + AccentGreen + "✓ Decrypted" + Reset
			} else if fMsg, failed := failedRowMessages[r.Index]; failed && fMsg != "" {
				statusStr = Bold + AccentCoral + "✗ Failed" + Reset
			} else if r.IsOnline {
				statusStr = AccentGreen + "● Online" + Reset
			} else {
				statusStr = AccentCoral + "○ Offline" + Reset
			}

			tblRows = append(tblRows, tableRow{Cells: []string{
				keyStr,
				hostStyle + r.Host + Reset,
				fileCell,
				statusStr,
			}})
		}

		tblRows = append(tblRows, tableRow{IsSection: true})
		if currentPage < totalPages {
			nextStart := currentPage*pageSize + 1
			nextEnd := (currentPage + 1) * pageSize
			if nextEnd > totalLinks {
				nextEnd = totalLinks
			}
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentAmber + "[N]" + Reset,
				Bold + AccentAmber + "Next Page ▶" + Reset,
				fmt.Sprintf("%sView links %d–%d (Page %d of %d)%s",
					AccentAmber, nextStart, nextEnd, currentPage+1, totalPages, Reset),
				"",
			}})
		}
		if currentPage > 1 {
			prevStart := (currentPage-2)*pageSize + 1
			prevEnd := (currentPage - 1) * pageSize
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentLavender + "[P]" + Reset,
				Bold + AccentLavender + "◀ Previous Page" + Reset,
				fmt.Sprintf("%sView links %d–%d (Page %d of %d)%s",
					AccentLavender, prevStart, prevEnd, currentPage-1, totalPages, Reset),
				"",
			}})
		}
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentGreen + "[A]" + Reset,
			Bold + TextMain + "Decrypt All Links" + Reset,
			fmt.Sprintf("%sExtract all %d links across all hosts%s", TextMuted, totalLinks, Reset),
			"",
		}})
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentAmber + "[Esc]" + Reset,
			TextMuted + "Back" + Reset,
			TextMuted + "Return to Host Selection without decrypting" + Reset,
			"",
		}})

		panelTitle := Bold + TextMain + "Select Individual Links" + Reset + fmt.Sprintf("%s (Showing %d of %d)%s", TextMuted, totalLinks, totalLinks, Reset)
		panelBorder := BorderSubtle
		if totalPages > 1 {
			navHint := "Press [N] for Next Page"
			if currentPage == totalPages {
				navHint = "Press [P] for Previous Page"
			} else if currentPage > 1 {
				navHint = "Press [N] Next Page  /  [P] Previous Page"
			}
			panelTitle = fmt.Sprintf("%sPAGE %d OF %d%s %s(Showing Links %d–%d of %d)%s %s│%s %s%s%s",
				Bold+AccentAmber, currentPage, totalPages, Reset,
				TextMain, startIdx+1, endIdx, totalLinks, Reset,
				BorderSubtle, Reset,
				Bold+AccentTeal, navHint, Reset)
			panelBorder = BorderAccent
		}

		printPanel(renderTable(cols, tblRows, true, UIWidth-4), panelTitle, panelBorder, 0, 1)

		fmt.Printf("  %sTip: Enter link numbers like%s %s1%s %sor%s %s1, 3, 5%s %sor%s %s2-6%s %sor press%s %s[A]%s %s/%s %s[Esc]%s %sinstantly.%s\n",
			TextMuted, Reset,
			Bold+AccentTeal, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, Reset,
			TextMuted, Reset,
			Bold+AccentGreen, Reset,
			TextMuted, Reset,
			Bold+AccentAmber, Reset,
			TextMuted, Reset)
		if totalPages > 1 {
			fmt.Printf("  %sInfo: You can type any link number%s %s1–%d%s %sfrom any page without flipping pages first.%s\n",
				TextMuted, Reset,
				Bold+TextMain, totalLinks, Reset,
				TextMuted, Reset)
		}

		var promptParts []string
		var instantKeys []string
		if totalLinks == 1 {
			promptParts = append(promptParts, "1")
		} else {
			promptParts = append(promptParts, fmt.Sprintf("1-%d", totalLinks))
		}
		if totalPages > 1 {
			instantKeys = append(instantKeys, "N", "P")
		}
		if currentPage < totalPages {
			promptParts = append(promptParts, "N=Next Page")
		}
		if currentPage > 1 {
			promptParts = append(promptParts, "P=Prev Page")
		}
		instantKeys = append(instantKeys, "A", "B")
		if hasWarning {
			instantKeys = append(instantKeys, "D")
		}
		promptParts = append(promptParts, "A", "Esc")
		promptHint := strings.Join(promptParts, ", ")

		inp, ok := readTextWithEscAndAbort(
			fmt.Sprintf("\n  %sSelect link(s) to decrypt [%s]: %s", AccentTeal, promptHint, Reset),
			instantKeys,
			func() bool { return isPageClosed(b, activeContainerPage) },
		)
		if !ok || isPageClosed(b, activeContainerPage) {
			return nil, false
		}
		if inp == "" || strings.EqualFold(inp, "B") || strings.EqualFold(inp, "ESC") {
			return nil, false
		}
		if hasWarning && strings.EqualFold(inp, "D") {
			warningMsg = ""
			continue
		}
		if totalPages > 1 && (strings.EqualFold(inp, "N") || strings.EqualFold(inp, "NEXT")) {
			if currentPage < totalPages {
				warningMsg = ""
				currentPage++
			} else {
				warningMsg = fmt.Sprintf("%s! You are already on the last page (Page %d of %d). Press [P] for Previous Page.%s", AccentAmber, currentPage, totalPages, Reset)
			}
			continue
		}
		if totalPages > 1 && (strings.EqualFold(inp, "P") || strings.EqualFold(inp, "PREV")) {
			if currentPage > 1 {
				warningMsg = ""
				currentPage--
			} else {
				warningMsg = fmt.Sprintf("%s! You are already on the first page (Page 1 of %d). Press [N] for Next Page.%s", AccentAmber, totalPages, Reset)
			}
			continue
		}

		indices, err := parseLinkSelectionInput(inp, totalLinks)
		if err != nil {
			warningMsg = fmt.Sprintf("%s! Invalid selection: %v. Try e.g. 1 or 1,3,5 or 2-4 or A.%s", AccentAmber, err, Reset)
			continue
		}

		var chosen []RowInfo
		for _, num := range indices {
			chosen = append(chosen, orderedRows[num-1])
		}
		return chosen, true
	}

	return nil, false
}

// ==============================================================================
// DEDICATED VIEW EXTRACTED LINKS PAGE ([V])
// ==============================================================================

func buildCumulativeExtractedEntries(
	hostList []string,
	hostsMap map[string][]RowInfo,
	decryptedRowURLs map[int]string,
) ([]ExtractedLinkViewItem, []string, map[string][]string, []string) {
	var allEntries []ExtractedLinkViewItem
	var extractedHosts []string
	validURLsByHost := make(map[string][]string)
	var allValidURLs []string

	for _, h := range hostList {
		var hostEntries []ExtractedLinkViewItem
		for _, r := range hostsMap[h] {
			if finalURL, ok := decryptedRowURLs[r.Index]; ok && finalURL != "" {
				hostEntries = append(hostEntries, ExtractedLinkViewItem{
					Host:     h,
					Filename: r.Filename,
					URL:      finalURL,
					Success:  true,
				})
				validURLsByHost[h] = append(validURLsByHost[h], finalURL)
				allValidURLs = append(allValidURLs, finalURL)
			}
		}
		if len(hostEntries) > 0 {
			extractedHosts = append(extractedHosts, h)
			totH := len(hostEntries)
			for i := range hostEntries {
				hostEntries[i].HostIndex = i + 1
				hostEntries[i].HostTotalCount = totH
			}
			allEntries = append(allEntries, hostEntries...)
		}
	}

	return allEntries, extractedHosts, validURLsByHost, allValidURLs
}

func countFailedRowsAndHosts(
	hostList []string,
	hostsMap map[string][]RowInfo,
	failedRowMessages map[int]string,
) (int, []string, map[string][]RowInfo) {
	totalFailed := 0
	var failedHosts []string
	failedByHost := make(map[string][]RowInfo)

	for _, h := range hostList {
		for _, r := range hostsMap[h] {
			if msg, ok := failedRowMessages[r.Index]; ok && msg != "" {
				if len(failedByHost[h]) == 0 {
					failedHosts = append(failedHosts, h)
				}
				failedByHost[h] = append(failedByHost[h], r)
				totalFailed++
			}
		}
	}
	return totalFailed, failedHosts, failedByHost
}

func showExtractedLinksScreen(
	b *rod.Browser,
	activeContainerPage *rod.Page,
	containerTitle string,
	totalContainerLinks int,
	hostList []string,
	hostsMap map[string][]RowInfo,
	decryptedRowURLs map[int]string,
	failedRowMessages map[int]string,
	showCNLBadge bool,
	cfg *AppConfig,
) string {
	allEntries, extractedHosts, validURLsByHost, allValidURLs := buildCumulativeExtractedEntries(
		hostList,
		hostsMap,
		decryptedRowURLs,
	)
	if len(allEntries) == 0 {
		return ""
	}

	entriesByHost := make(map[string][]ExtractedLinkViewItem)
	for _, e := range allEntries {
		entriesByHost[e.Host] = append(entriesByHost[e.Host], e)
	}

	var copyableHosts []string
	for _, h := range extractedHosts {
		if len(validURLsByHost[h]) > 0 {
			copyableHosts = append(copyableHosts, h)
		}
	}

	const pageSize = 10
	activeHostFilter := ""
	currentPage := 1
	statusBanner := ""
	statusBorder := AccentGreen

	for !isPageClosed(b, activeContainerPage) {
		entries := allEntries
		if activeHostFilter != "" {
			entries = entriesByHost[activeHostFilter]
		}
		totalEntries := len(entries)
		totalPages := (totalEntries + pageSize - 1) / pageSize
		if totalPages < 1 {
			totalPages = 1
		}
		if currentPage > totalPages {
			currentPage = totalPages
		}

		totalFailed, failedHosts, _ := countFailedRowsAndHosts(hostList, hostsMap, failedRowMessages)

		breadcrumb := "App / Container / View Extracted Links"
		if activeHostFilter != "" {
			breadcrumb = fmt.Sprintf("App / Container / View Extracted Links (%s)", activeHostFilter)
		}
		if totalPages > 1 {
			if activeHostFilter != "" {
				breadcrumb = fmt.Sprintf("App / Container / View Extracted Links (%s — Page %d of %d)", activeHostFilter, currentPage, totalPages)
			} else {
				breadcrumb = fmt.Sprintf("App / Container / View Extracted Links (Page %d of %d)", currentPage, totalPages)
			}
		}
		printAppHeader(
			breadcrumb,
			!isDebug(cfg),
			fmt.Sprintf("Extracted Links — %s", containerTitle),
		)

		if activeHostFilter != "" {
			renderContainerInfoPanel(containerTitle, 0, 0, activeHostFilter, totalEntries, showCNLBadge)
		} else {
			renderContainerInfoPanel(containerTitle, totalContainerLinks, len(hostList), "", 0, showCNLBadge)
		}

		startIdx := (currentPage - 1) * pageSize
		endIdx := startIdx + pageSize
		if endIdx > totalEntries {
			endIdx = totalEntries
		}

		var linkLines []string
		prevHost := ""
		for idx := startIdx; idx < endIdx; idx++ {
			entry := entries[idx]
			if entry.Host != prevHost {
				if prevHost != "" {
					linkLines = append(linkLines, "")
				}
				hostHeaderTitle := fmt.Sprintf("%sHost: %s (%d links)%s",
					Bold+AccentLavender, entry.Host, entry.HostTotalCount, Reset)
				if activeHostFilter != "" && len(extractedHosts) > 1 {
					hostHeaderTitle = fmt.Sprintf("%sHost: %s (%d links)%s %s│ Filtered View (Press [A] for All Hosts)%s",
						Bold+AccentLavender, entry.Host, entry.HostTotalCount, Reset,
						TextMuted, Reset)
				}
				linkLines = append(linkLines, formatRuleLine("─", hostHeaderTitle, UIWidth-6))
				prevHost = entry.Host
			}
			formatted := formatResolvedItemMarkup(
				entry.HostIndex,
				entry.HostTotalCount,
				entry.Filename,
				entry.URL,
				entry.Success,
			)
			linkLines = append(linkLines, strings.Split(formatted, "\n")...)
		}

		var panelTitle string
		if activeHostFilter != "" {
			panelTitle = fmt.Sprintf("%sEXTRACTED LINKS — %s%s %s(Showing %d of %d)%s",
				Bold+AccentTeal, strings.ToUpper(activeHostFilter), Reset,
				TextMain, totalEntries, totalEntries, Reset)
		} else {
			hostWord := "hosts"
			if len(extractedHosts) == 1 {
				hostWord = "host"
			}
			panelTitle = fmt.Sprintf("%sEXTRACTED LINKS%s %s(Showing %d of %d, %d %s)%s",
				Bold+AccentTeal, Reset,
				TextMain, totalEntries, totalEntries, len(extractedHosts), hostWord, Reset)
		}
		panelBorder := BorderAccent

		if totalPages > 1 {
			navHint := "Press [N] for Next Page"
			if currentPage == totalPages {
				navHint = "Press [P] for Previous Page"
			} else if currentPage > 1 {
				navHint = "Press [N] Next Page  /  [P] Previous Page"
			}
			hostTag := ""
			if activeHostFilter != "" {
				hostTag = fmt.Sprintf(" [%s]", activeHostFilter)
			}
			panelTitle = fmt.Sprintf("%sPAGE %d OF %d%s%s %s(Showing Links %d–%d of %d)%s %s│%s %s%s%s",
				Bold+AccentAmber, currentPage, totalPages, hostTag, Reset,
				TextMain, startIdx+1, endIdx, totalEntries, Reset,
				BorderSubtle, Reset,
				Bold+AccentTeal, navHint, Reset)
		}

		printPanel(linkLines, panelTitle, panelBorder, 0, 2)

		hasBanner := statusBanner != ""
		if hasBanner {
			printDismissiblePanel([]string{"  " + statusBanner}, "", statusBorder, 0, 1)
		}

		cols := []tableCol{
			{Header: "Key", Width: 6, Justify: "center", NoWrap: true},
			{Header: "Action", Width: 26, Justify: "left", NoWrap: true},
			{Header: "Details", Width: 0, Justify: "left", NoWrap: true},
		}

		var ctrlRows []tableRow
		var validKeys []string
		var promptParts []string

		if currentPage < totalPages {
			nextStart := currentPage*pageSize + 1
			nextEnd := (currentPage + 1) * pageSize
			if nextEnd > totalEntries {
				nextEnd = totalEntries
			}
			ctrlRows = append(ctrlRows, tableRow{Cells: []string{
				Bold + AccentAmber + "[N]" + Reset,
				Bold + AccentAmber + "Next Page ▶" + Reset,
				fmt.Sprintf("%sView extracted links %d–%d (Page %d of %d)%s",
					AccentAmber, nextStart, nextEnd, currentPage+1, totalPages, Reset),
			}})
			validKeys = append(validKeys, "N")
			promptParts = append(promptParts, "N=Next")
		}
		if currentPage > 1 {
			prevStart := (currentPage-2)*pageSize + 1
			prevEnd := (currentPage - 1) * pageSize
			ctrlRows = append(ctrlRows, tableRow{Cells: []string{
				Bold + AccentLavender + "[P]" + Reset,
				Bold + AccentLavender + "◀ Previous Page" + Reset,
				fmt.Sprintf("%sView extracted links %d–%d (Page %d of %d)%s",
					AccentLavender, prevStart, prevEnd, currentPage-1, totalPages, Reset),
			}})
			validKeys = append(validKeys, "P")
			promptParts = append(promptParts, "P=Prev")
		}

		if len(extractedHosts) > 1 {
			if activeHostFilter == "" {
				ctrlRows = append(ctrlRows, tableRow{Cells: []string{
					Bold + AccentMauve + "[F]" + Reset,
					TextMain + "Filter / View by Host" + Reset,
					fmt.Sprintf("%sView links for a single host (%d hosts available)%s",
						TextMuted, len(extractedHosts), Reset),
				}})
				validKeys = append(validKeys, "F")
				promptParts = append(promptParts, "F=Filter Host")
			} else {
				ctrlRows = append(ctrlRows, tableRow{Cells: []string{
					Bold + AccentMauve + "[F]" + Reset,
					TextMain + "Switch Host Filter" + Reset,
					fmt.Sprintf("%sViewing: %s%s%s (%d links) │ Switch to another host%s",
						TextMuted, Bold+AccentTeal, activeHostFilter, Reset+TextMuted, totalEntries, Reset),
				}})
				ctrlRows = append(ctrlRows, tableRow{Cells: []string{
					Bold + AccentLavender + "[A]" + Reset,
					TextMain + "Show All Hosts" + Reset,
					fmt.Sprintf("%sReturn to combined view (%d links, %d hosts)%s",
						TextMuted, len(allEntries), len(extractedHosts), Reset),
				}})
				validKeys = append(validKeys, "F", "A")
				promptParts = append(promptParts, "F=Switch Host", "A=All Hosts")
			}
		}

		if activeHostFilter != "" {
			urlsForActive := validURLsByHost[activeHostFilter]
			if len(urlsForActive) > 0 {
				ctrlRows = append(ctrlRows, tableRow{Cells: []string{
					Bold + AccentGreen + "[C]" + Reset,
					Bold + TextMain + "Copy Shown Host URLs" + Reset,
					fmt.Sprintf("%sCopy all %d decrypted URL(s) for [%s] to Clipboard%s",
						TextMuted, len(urlsForActive), activeHostFilter, Reset),
				}})
				validKeys = append(validKeys, "C")
				promptParts = append(promptParts, "C=Copy Host")
			}
		} else if len(allValidURLs) > 0 {
			hostWord := "host"
			if len(copyableHosts) != 1 {
				hostWord = "hosts"
			}
			ctrlRows = append(ctrlRows, tableRow{Cells: []string{
				Bold + AccentGreen + "[C]" + Reset,
				Bold + TextMain + "Copy All Extracted URLs" + Reset,
				fmt.Sprintf("%sCopy all %d decrypted URL(s) (%d %s) to Clipboard%s",
					TextMuted, len(allValidURLs), len(copyableHosts), hostWord, Reset),
			}})
			validKeys = append(validKeys, "C")
			promptParts = append(promptParts, "C=Copy All")
		}

		if len(copyableHosts) > 1 {
			ctrlRows = append(ctrlRows, tableRow{Cells: []string{
				Bold + AccentTeal + "[H]" + Reset,
				TextMain + "Copy URLs by Host" + Reset,
				fmt.Sprintf("%sSelect a single host to copy its URLs (%d hosts available)%s",
					TextMuted, len(copyableHosts), Reset),
			}})
			validKeys = append(validKeys, "H")
			promptParts = append(promptParts, "H=Copy Host")
		}

		if totalFailed > 0 {
			fHostWord := "host"
			if len(failedHosts) != 1 {
				fHostWord = "hosts"
			}
			ctrlRows = append(ctrlRows, tableRow{Cells: []string{
				Bold + AccentCoral + "[R]" + Reset,
				Bold + TextMain + "View / Retry Failed Links" + Reset,
				fmt.Sprintf("%sInspect & retry %d failed link(s) (%d %s)%s",
					AccentCoral, totalFailed, len(failedHosts), fHostWord, Reset),
			}})
			validKeys = append(validKeys, "R")
			promptParts = append(promptParts, "R=Failed Links")
		}

		saveToFileEnabled := cfg.GetBool("Output", "save_to_file", true)
		if saveToFileEnabled {
			ctrlRows = append(ctrlRows, tableRow{Cells: []string{
				Bold + AccentAmber + "[O]" + Reset,
				TextMain + "Open Output Folder" + Reset,
				TextMuted + "Open saved .txt folder in Windows Explorer" + Reset,
			}})
			validKeys = append(validKeys, "O")
			promptParts = append(promptParts, "O=Folder")
		}
		if hasBanner {
			validKeys = append(validKeys, "D")
		}
		validKeys = append(validKeys, "B", "V")
		promptParts = append(promptParts, "Esc=Back")

		ctrlRows = append(ctrlRows, tableRow{Cells: []string{
			Bold + AccentAmber + "[Esc]" + Reset,
			TextMuted + "Back to Host Selection" + Reset,
			TextMuted + "Return to container host list" + Reset,
		}})

		actionTitle := TextMuted + "Select an Action" + Reset
		printPanel(renderTable(cols, ctrlRows, false, UIWidth-4), actionTitle, BorderSubtle, 0, 1)

		key := waitForSingleKey(
			fmt.Sprintf("\n  %sPress key [%s]: %s", AccentTeal, strings.Join(promptParts, ", "), Reset),
			validKeys,
			0,
			func() bool { return isPageClosed(b, activeContainerPage) },
			true,
		)

		if key == "" || key == "ESC" || key == "B" || key == "V" || isPageClosed(b, activeContainerPage) {
			return ""
		} else if key == "D" && hasBanner {
			statusBanner = ""
			continue
		} else if key == "R" && totalFailed > 0 {
			return "OPEN_FAILED_LINKS"
		} else if key == "N" && currentPage < totalPages {
			statusBanner = ""
			currentPage++
		} else if key == "P" && currentPage > 1 {
			statusBanner = ""
			currentPage--
		} else if key == "A" && activeHostFilter != "" {
			activeHostFilter = ""
			currentPage = 1
			statusBanner = fmt.Sprintf("%s✓ Showing all %d extracted links (%d hosts).%s",
				AccentGreen, len(allEntries), len(extractedHosts), Reset)
			statusBorder = AccentGreen
		} else if key == "F" && len(extractedHosts) > 1 {
			var hostOpts []string
			for i, h := range extractedHosts {
				labelStyle := TextMain
				if h == activeHostFilter {
					labelStyle = Bold + AccentGreen
				}
				hostOpts = append(hostOpts, fmt.Sprintf("%s[%d]%s %s%s%s %s(%d)%s",
					Bold+AccentTeal, i+1, Reset,
					labelStyle, h, Reset,
					TextMuted, len(entriesByHost[h]), Reset))
			}
			filterValidLetters := []string{"B"}
			promptRange := fmt.Sprintf("1-%d, Esc", len(extractedHosts))
			if activeHostFilter != "" {
				hostOpts = append(hostOpts, fmt.Sprintf("%s[A]%s %sAll Hosts (%d)%s",
					Bold+AccentLavender, Reset, TextMain, len(allEntries), Reset))
				filterValidLetters = append(filterValidLetters, "A")
				promptRange = fmt.Sprintf("1-%d, A=All, Esc", len(extractedHosts))
			}
			hostOpts = append(hostOpts, fmt.Sprintf("%s[Esc]%s %sCancel%s", Bold+AccentAmber, Reset, TextMuted, Reset))
			fmt.Printf("\n  %sSelect host to view:%s  %s\n", TextMuted, Reset, strings.Join(hostOpts, "   "))

			fChoice := waitForSingleKey(
				fmt.Sprintf("  %sPress host number [%s]: %s", AccentTeal, promptRange, Reset),
				filterValidLetters,
				len(extractedHosts),
				func() bool { return isPageClosed(b, activeContainerPage) },
				true,
			)
			if fChoice == "A" && activeHostFilter != "" {
				activeHostFilter = ""
				currentPage = 1
				statusBanner = fmt.Sprintf("%s✓ Showing all %d extracted links (%d hosts).%s",
					AccentGreen, len(allEntries), len(extractedHosts), Reset)
				statusBorder = AccentGreen
			} else if fIdx, err := strconv.Atoi(fChoice); err == nil && fIdx >= 1 && fIdx <= len(extractedHosts) {
				chosenHost := extractedHosts[fIdx-1]
				activeHostFilter = chosenHost
				currentPage = 1
				statusBanner = fmt.Sprintf("%s✓ Filtered view to [%s] (%d links). Press [A] anytime to show all hosts.%s",
					AccentGreen, chosenHost, len(entriesByHost[chosenHost]), Reset)
				statusBorder = AccentGreen
			}
		} else if key == "C" {
			if activeHostFilter != "" {
				urlsForActive := validURLsByHost[activeHostFilter]
				if len(urlsForActive) > 0 && copyTextToClipboard(strings.Join(urlsForActive, "\n")) {
					statusBanner = fmt.Sprintf("%s✓ Copied %d decrypted URL(s) for [%s] to Windows Clipboard!%s",
						Bold+AccentGreen, len(urlsForActive), activeHostFilter, Reset)
					statusBorder = AccentGreen
				} else {
					statusBanner = fmt.Sprintf("%s! Could not copy URLs for [%s] to Windows Clipboard.%s",
						AccentCoral, activeHostFilter, Reset)
					statusBorder = AccentCoral
				}
			} else if len(allValidURLs) > 0 {
				if copyTextToClipboard(strings.Join(allValidURLs, "\n")) {
					hostWord := "host"
					if len(copyableHosts) != 1 {
						hostWord = "hosts"
					}
					statusBanner = fmt.Sprintf("%s✓ Copied all %d decrypted URL(s) (%d %s) to Windows Clipboard!%s",
						Bold+AccentGreen, len(allValidURLs), len(copyableHosts), hostWord, Reset)
					statusBorder = AccentGreen
				} else {
					statusBanner = fmt.Sprintf("%s! Could not copy URLs to Windows Clipboard.%s", AccentCoral, Reset)
					statusBorder = AccentCoral
				}
			}
		} else if key == "H" && len(copyableHosts) > 1 {
			var hostOpts []string
			for i, h := range copyableHosts {
				hostOpts = append(hostOpts, fmt.Sprintf("%s[%d]%s %s%s%s %s(%d)%s",
					Bold+AccentTeal, i+1, Reset,
					TextMain, h, Reset,
					TextMuted, len(validURLsByHost[h]), Reset))
			}
			hostOpts = append(hostOpts, fmt.Sprintf("%s[Esc]%s %sCancel%s", Bold+AccentAmber, Reset, TextMuted, Reset))
			fmt.Printf("\n  %sSelect host to copy:%s  %s\n", TextMuted, Reset, strings.Join(hostOpts, "   "))

			hChoice := waitForSingleKey(
				fmt.Sprintf("  %sPress host number [1-%d, Esc]: %s", AccentTeal, len(copyableHosts), Reset),
				[]string{"B"},
				len(copyableHosts),
				func() bool { return isPageClosed(b, activeContainerPage) },
				true,
			)
			if hIdx, err := strconv.Atoi(hChoice); err == nil && hIdx >= 1 && hIdx <= len(copyableHosts) {
				chosenHost := copyableHosts[hIdx-1]
				urlsForChosen := validURLsByHost[chosenHost]
				if len(urlsForChosen) > 0 && copyTextToClipboard(strings.Join(urlsForChosen, "\n")) {
					statusBanner = fmt.Sprintf("%s✓ Copied %d decrypted URL(s) for [%s] to Windows Clipboard!%s",
						Bold+AccentGreen, len(urlsForChosen), chosenHost, Reset)
					statusBorder = AccentGreen
				} else {
					statusBanner = fmt.Sprintf("%s! Could not copy URLs for [%s] to Windows Clipboard.%s",
						AccentCoral, chosenHost, Reset)
					statusBorder = AccentCoral
				}
			}
		} else if key == "O" && saveToFileEnabled {
			saveDir := resolveSaveDir(cfg)
			openFolderInExplorer(saveDir)
			statusBanner = fmt.Sprintf("%s✓ Opened folder in Explorer:%s %s%s%s",
				AccentGreen, Reset, AccentTeal, saveDir, Reset)
			statusBorder = AccentGreen
		}
	}
	return ""
}

// ==============================================================================
// DEDICATED VIEW / RETRY FAILED LINKS PAGE ([R])
// ==============================================================================

func formatFailureReasonBadge(rawMsg string) string {
	lower := strings.ToLower(rawMsg)
	switch {
	case strings.Contains(lower, "network"):
		return Bold + AccentCoral + "✗ Network Error" + Reset
	case strings.Contains(lower, "timeout"):
		return Bold + AccentCoral + "✗ Timeout (20s)" + Reset
	case strings.Contains(lower, "harvest") || strings.Contains(lower, "button"):
		return Bold + AccentCoral + "✗ Button Harvest" + Reset
	default:
		return Bold + AccentCoral + "✗ Failed" + Reset
	}
}
func showFailedLinksScreen(
	session *SessionHolder,
	b *rod.Browser,
	activeContainerPage *rod.Page,
	keepalivePage *rod.Page,
	workerHolder *WorkerHolder,
	containerTitle string,
	containerURL string,
	totalContainerLinks int,
	hostList []string,
	hostsMap map[string][]RowInfo,
	cnlRowURLs map[int]string,
	decryptedRowURLs map[int]string,
	failedRowMessages map[int]string,
	harvestedCache map[int]string,
	decryptedStatus map[string][2]int,
	showCNLBadge bool,
	cfg *AppConfig,
) ([]HostBatch, []string, bool) {
	var sessionRecoveredByHostOrder []string
	sessionRecoveredItemsByHost := make(map[string][]DisplayBatchItem)
	var sessionRecoveredURLs []string
	var statusBanners []string

	buildRecoveredBatches := func() []HostBatch {
		var out []HostBatch
		for _, h := range sessionRecoveredByHostOrder {
			if items := sessionRecoveredItemsByHost[h]; len(items) > 0 {
				out = append(out, HostBatch{
					Host:  h,
					Items: items,
				})
			}
		}
		return out
	}

	const pageSize = 25
	currentPage := 1

	for !isPageClosed(b, activeContainerPage) {
		totalFailed, failedHosts, failedByHost := countFailedRowsAndHosts(hostList, hostsMap, failedRowMessages)
		if totalFailed == 0 {
			// Scenario C: All failed links recovered! Update .txt files silently & return to Host Selection.
			var exitBanners []string
			for _, h := range sessionRecoveredByHostOrder {
				totalHostRows := len(hostsMap[h])
				var cumulativeForHost []ExtractedURL
				for _, r := range hostsMap[h] {
					if u, ok := decryptedRowURLs[r.Index]; ok && u != "" {
						cumulativeForHost = append(cumulativeForHost, ExtractedURL{r.Filename, u})
					}
				}
				_ = saveHostURLs(h, containerTitle, containerURL, cumulativeForHost, cfg)
				decryptedStatus[h] = [2]int{len(cumulativeForHost), totalHostRows}
			}
			if cfg.GetBool("Output", "copy_to_clipboard", false) && len(sessionRecoveredURLs) > 0 {
				if copyTextToClipboard(strings.Join(sessionRecoveredURLs, "\n")) {
					exitBanners = append(exitBanners,
						fmt.Sprintf("%s✓ Auto-copied %d recovered URL(s) to Windows Clipboard!%s",
							Bold+AccentMauve, len(sessionRecoveredURLs), Reset))
				}
			}
			if len(sessionRecoveredURLs) > 0 {
				exitBanners = append(exitBanners,
					fmt.Sprintf("%s✓ All %d failed link(s) recovered! Press%s %s[V]%s %sto view extracted links or%s %s[C]%s %sto copy the %d recovered URL(s).%s",
						Bold+AccentGreen, len(sessionRecoveredURLs), Reset,
						Bold+AccentTeal, Reset,
						TextMuted, Reset,
						Bold+AccentLavender, Reset,
						TextMuted, len(sessionRecoveredURLs), Reset))
			}
			return buildRecoveredBatches(), exitBanners, false
		}

		var orderedFailedRows []RowInfo
		for _, h := range failedHosts {
			orderedFailedRows = append(orderedFailedRows, failedByHost[h]...)
		}

		totalPages := (totalFailed + pageSize - 1) / pageSize
		if totalPages < 1 {
			totalPages = 1
		}
		if currentPage > totalPages {
			currentPage = totalPages
		}

		breadcrumb := "App / Container / Failed Links"
		if totalPages > 1 {
			breadcrumb = fmt.Sprintf("App / Container / Failed Links (Page %d of %d)", currentPage, totalPages)
		}
		printAppHeader(
			breadcrumb,
			!isDebug(cfg),
			fmt.Sprintf("Failed Links — %s", containerTitle),
		)

		renderContainerInfoPanel(containerTitle, totalContainerLinks, len(hostList), "", 0, showCNLBadge)

		hasBanner := len(statusBanners) > 0
		if hasBanner {
			var bLines []string
			bannerBorder := AccentGreen
			for _, bMsg := range statusBanners {
				bLines = append(bLines, "  "+bMsg)
				if strings.Contains(bMsg, AccentCoral) {
					bannerBorder = AccentCoral
				} else if strings.Contains(bMsg, AccentAmber) && bannerBorder != AccentCoral {
					bannerBorder = AccentAmber
				}
			}
			printDismissiblePanel(bLines, "", bannerBorder, 0, 1)
		}

		const filenameColWidth = 53
		cols := []tableCol{
			{Header: "Key", Width: 6, Justify: "center", NoWrap: true},
			{Header: "Host Provider", Width: 16, Justify: "left", NoWrap: true},
			{Header: "Filename", Width: filenameColWidth, Justify: "left", NoWrap: true},
			{Header: "Failure Reason", Width: 18, Justify: "right", NoWrap: true},
		}

		startIdx := (currentPage - 1) * pageSize
		endIdx := startIdx + pageSize
		if endIdx > totalFailed {
			endIdx = totalFailed
		}

		var tblRows []tableRow
		prevHost := ""
		for idx := startIdx; idx < endIdx; idx++ {
			r := orderedFailedRows[idx]
			itemNum := idx + 1
			if prevHost != "" && prevHost != r.Host {
				tblRows = append(tblRows, tableRow{IsSection: true})
			}
			prevHost = r.Host

			keyStr := fmt.Sprintf("%s[%d]%s", Bold+AccentTeal, itemNum, Reset)
			fileCell := truncateMiddlePlain(r.Filename, filenameColWidth, TextMain)
			reasonCell := formatFailureReasonBadge(failedRowMessages[r.Index])

			tblRows = append(tblRows, tableRow{Cells: []string{
				keyStr,
				TextMain + r.Host + Reset,
				fileCell,
				reasonCell,
			}})
		}

		tblRows = append(tblRows, tableRow{IsSection: true})
		if currentPage < totalPages {
			nextStart := currentPage*pageSize + 1
			nextEnd := (currentPage + 1) * pageSize
			if nextEnd > totalFailed {
				nextEnd = totalFailed
			}
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentAmber + "[N]" + Reset,
				Bold + AccentAmber + "Next Page ▶" + Reset,
				fmt.Sprintf("%sView failed links %d–%d (Page %d of %d)%s",
					AccentAmber, nextStart, nextEnd, currentPage+1, totalPages, Reset),
				"",
			}})
		}
		if currentPage > 1 {
			prevStart := (currentPage-2)*pageSize + 1
			prevEnd := (currentPage - 1) * pageSize
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentLavender + "[P]" + Reset,
				Bold + AccentLavender + "◀ Previous Page" + Reset,
				fmt.Sprintf("%sView failed links %d–%d (Page %d of %d)%s",
					AccentLavender, prevStart, prevEnd, currentPage-1, totalPages, Reset),
				"",
			}})
		}

		fHostWord := "host"
		if len(failedHosts) != 1 {
			fHostWord = "hosts"
		}
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentGreen + "[A]" + Reset,
			Bold + TextMain + "Retry All Failed" + Reset,
			fmt.Sprintf("%sRe-run decryption for all %d failed link(s) (%d %s)%s",
				TextMuted, totalFailed, len(failedHosts), fHostWord, Reset),
			"",
		}})

		if len(failedHosts) > 1 {
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentTeal + "[H]" + Reset,
				TextMain + "Retry by Host" + Reset,
				fmt.Sprintf("%sSelect a single host to retry its failed links (%d hosts)%s",
					TextMuted, len(failedHosts), Reset),
				"",
			}})
		}

		if len(sessionRecoveredURLs) > 0 {
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentLavender + "[C]" + Reset,
				Bold + TextMain + "Copy Recovered URLs" + Reset,
				fmt.Sprintf("%sCopy %d newly recovered URL(s) from retries to Clipboard%s",
					TextMuted, len(sessionRecoveredURLs), Reset),
				"",
			}})
		}

		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentAmber + "[Esc]" + Reset,
			TextMuted + "Back" + Reset,
			TextMuted + "Return to Host Selection" + Reset,
			"",
		}})

		panelTitle := fmt.Sprintf("%sFAILED LINKS%s %s(%d failed, %d %s)%s",
			Bold+AccentCoral, Reset,
			TextMain, totalFailed, len(failedHosts), fHostWord, Reset)
		panelBorder := AccentCoral
		if totalPages > 1 {
			navHint := "Press [N] for Next Page"
			if currentPage == totalPages {
				navHint = "Press [P] for Previous Page"
			} else if currentPage > 1 {
				navHint = "Press [N] Next Page  /  [P] Previous Page"
			}
			panelTitle = fmt.Sprintf("%sPAGE %d OF %d%s %s(Showing Failed Links %d–%d of %d)%s %s│%s %s%s%s",
				Bold+AccentAmber, currentPage, totalPages, Reset,
				TextMain, startIdx+1, endIdx, totalFailed, Reset,
				BorderSubtle, Reset,
				Bold+AccentTeal, navHint, Reset)
		}

		printPanel(renderTable(cols, tblRows, true, UIWidth-4), panelTitle, panelBorder, 0, 1)

		fmt.Printf("  %sTip: Enter failed link numbers like%s %s1%s %sor%s %s1, 3%s %sor%s %s1-2%s %sor press%s %s[A]%s %s/%s %s[Esc]%s %sinstantly.%s\n",
			TextMuted, Reset,
			Bold+AccentTeal, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, Reset,
			TextMuted, Reset,
			Bold+AccentTeal, Reset,
			TextMuted, Reset,
			Bold+AccentGreen, Reset,
			TextMuted, Reset,
			Bold+AccentAmber, Reset,
			TextMuted, Reset)

		var promptParts []string
		var instantKeys []string
		if totalFailed == 1 {
			promptParts = append(promptParts, "1")
		} else {
			promptParts = append(promptParts, fmt.Sprintf("1-%d", totalFailed))
		}
		if totalPages > 1 {
			instantKeys = append(instantKeys, "N", "P")
		}
		if currentPage < totalPages {
			promptParts = append(promptParts, "N=Next")
		}
		if currentPage > 1 {
			promptParts = append(promptParts, "P=Prev")
		}
		promptParts = append(promptParts, "A=Retry All")
		instantKeys = append(instantKeys, "A", "B")
		if len(failedHosts) > 1 {
			promptParts = append(promptParts, "H=Retry Host")
			instantKeys = append(instantKeys, "H")
		}
		if len(sessionRecoveredURLs) > 0 {
			promptParts = append(promptParts, "C=Copy Recovered")
			instantKeys = append(instantKeys, "C")
		}
		if hasBanner {
			instantKeys = append(instantKeys, "D")
		}
		promptParts = append(promptParts, "Esc=Back")

		inp, ok := readTextWithEscAndAbort(
			fmt.Sprintf("\n  %sSelect failed link(s) to retry [%s]: %s", AccentTeal, strings.Join(promptParts, ", "), Reset),
			instantKeys,
			func() bool { return isPageClosed(b, activeContainerPage) },
		)
		if !ok || isPageClosed(b, activeContainerPage) {
			if isPageClosed(b, activeContainerPage) {
				return buildRecoveredBatches(), nil, true
			}
			break
		}
		trimmed := strings.TrimSpace(inp)
		if trimmed == "" || strings.EqualFold(trimmed, "B") || strings.EqualFold(trimmed, "ESC") {
			break
		}
		if hasBanner && strings.EqualFold(trimmed, "D") {
			statusBanners = nil
			continue
		}
		if totalPages > 1 && (strings.EqualFold(trimmed, "N") || strings.EqualFold(trimmed, "NEXT")) {
			if currentPage < totalPages {
				statusBanners = nil
				currentPage++
			} else {
				statusBanners = []string{fmt.Sprintf("%s! Already on the last page (Page %d of %d).%s", AccentAmber, currentPage, totalPages, Reset)}
			}
			continue
		}
		if totalPages > 1 && (strings.EqualFold(trimmed, "P") || strings.EqualFold(trimmed, "PREV")) {
			if currentPage > 1 {
				statusBanners = nil
				currentPage--
			} else {
				statusBanners = []string{fmt.Sprintf("%s! Already on the first page (Page 1 of %d).%s", AccentAmber, totalPages, Reset)}
			}
			continue
		}

		if len(sessionRecoveredURLs) > 0 && strings.EqualFold(trimmed, "C") {
			if copyTextToClipboard(strings.Join(sessionRecoveredURLs, "\n")) {
				statusBanners = []string{
					fmt.Sprintf("%s✓ Copied %d newly recovered URL(s) to Windows Clipboard!%s",
						Bold+AccentGreen, len(sessionRecoveredURLs), Reset),
				}
			} else {
				statusBanners = []string{
					fmt.Sprintf("%s! Could not copy recovered URLs to Windows Clipboard.%s", AccentCoral, Reset),
				}
			}
			continue
		}

		var rowsToRetry []RowInfo

		if len(failedHosts) > 1 && strings.EqualFold(trimmed, "H") {
			var hostOpts []string
			for i, h := range failedHosts {
				hostOpts = append(hostOpts, fmt.Sprintf("%s[%d]%s %s%s%s %s(%d failed)%s",
					Bold+AccentTeal, i+1, Reset,
					TextMain, h, Reset,
					AccentCoral, len(failedByHost[h]), Reset))
			}
			hostOpts = append(hostOpts, fmt.Sprintf("%s[Esc]%s %sCancel%s", Bold+AccentAmber, Reset, TextMuted, Reset))
			fmt.Printf("\n  %sSelect host to retry:%s  %s\n", TextMuted, Reset, strings.Join(hostOpts, "   "))

			hChoice := waitForSingleKey(
				fmt.Sprintf("  %sPress host number [1-%d, Esc]: %s", AccentTeal, len(failedHosts), Reset),
				[]string{"B"},
				len(failedHosts),
				func() bool { return isPageClosed(b, activeContainerPage) },
				true,
			)
			if isPageClosed(b, activeContainerPage) {
				return buildRecoveredBatches(), nil, true
			}
			hIdx, err := strconv.Atoi(hChoice)
			if err != nil || hIdx < 1 || hIdx > len(failedHosts) {
				continue
			}
			chosenHost := failedHosts[hIdx-1]
			rowsToRetry = failedByHost[chosenHost]
		} else {
			indices, err := parseLinkSelectionInput(trimmed, totalFailed)
			if err != nil {
				statusBanners = []string{
					fmt.Sprintf("%s! Invalid selection: %v. Try e.g. 1 or 1, 2 or A.%s", AccentAmber, err, Reset),
				}
				continue
			}
			for _, num := range indices {
				rowsToRetry = append(rowsToRetry, orderedFailedRows[num-1])
			}
		}

		if len(rowsToRetry) == 0 {
			continue
		}

		statusBanners = nil

		// Group selected failed rows by host in container order
		type retryHostJob struct {
			Host string
			Rows []RowInfo
		}
		groupedRetry := make(map[string][]RowInfo)
		var retryHostOrder []string
		for _, r := range rowsToRetry {
			if _, exists := groupedRetry[r.Host]; !exists {
				retryHostOrder = append(retryHostOrder, r.Host)
			}
			groupedRetry[r.Host] = append(groupedRetry[r.Host], r)
		}
		var retryJobs []retryHostJob
		for _, h := range retryHostOrder {
			retryJobs = append(retryJobs, retryHostJob{Host: h, Rows: groupedRetry[h]})
		}

		userCancelledRetry := false
		browserClosedDuringRetry := false
		recoveredInThisAttempt := 0
		failedAgainInThisAttempt := 0
		var updatedHostsInAttempt []string
		useInstantCNL := cfg.GetBool("Behavior", "instant_cnl", true)

		for _, job := range retryJobs {
			if userCancelledRetry || browserClosedDuringRetry {
				break
			}
			if isPageClosed(b, activeContainerPage) {
				browserClosedDuringRetry = true
				break
			}

			targetHost := job.Host
			selectedRows := job.Rows
			recoveredForHostInAttempt := 0

			// If user re-enabled Instant CNL in Settings and CNL URLs are bound for all selected rows, recover instantaneously
			canRecoverViaCNL := false
			if useInstantCNL && len(selectedRows) > 0 {
				allHaveCNL := true
				for _, r := range selectedRows {
					if cnlRowURLs[r.Index] == "" {
						allHaveCNL = false
						break
					}
				}
				canRecoverViaCNL = allHaveCNL
			}

			if canRecoverViaCNL {
				for _, r := range selectedRows {
					finalURL := cnlRowURLs[r.Index]
					decryptedRowURLs[r.Index] = finalURL
					delete(failedRowMessages, r.Index)
					recoveredInThisAttempt++
					recoveredForHostInAttempt++
					if len(sessionRecoveredItemsByHost[targetHost]) == 0 {
						sessionRecoveredByHostOrder = append(sessionRecoveredByHostOrder, targetHost)
					}
					sessionRecoveredItemsByHost[targetHost] = append(sessionRecoveredItemsByHost[targetHost], DisplayBatchItem{
						Filename: r.Filename,
						URL:      finalURL,
						Success:  true,
					})
					sessionRecoveredURLs = append(sessionRecoveredURLs, finalURL)
				}
			} else {
				printAppHeader(
					fmt.Sprintf("App / Container / Retrying Failed (%s)", targetHost),
					!isDebug(cfg),
					fmt.Sprintf("Retrying %s (%d failed links)...", targetHost, len(selectedRows)),
				)
				renderContainerInfoPanel(containerTitle, 0, 0, targetHost, len(selectedRows), false)
				printCancelTip("Failed Links")
				drainKeyboardBuffer()

				// Clear any stale harvested /Link/ URL for the rows being retried so Step 1/2 clicks fresh
				for _, r := range selectedRows {
					delete(harvestedCache, r.Index)
				}

				type harvestedItem struct {
					RowIndex int
					Filename string
					LinkURL  string
				}
				var harvestedLinks []harvestedItem

				if !isDebug(cfg) {
					renderProgressBarLine(0, len(selectedRows), 0)
					for idx, row := range selectedRows {
						if checkCancelKeyPressed() {
							userCancelledRetry = true
							break
						}
						if isPageClosed(b, activeContainerPage) {
							browserClosedDuringRetry = true
							break
						}
						linkURL, hErr := harvestIntermediateLinkURL(session, b, activeContainerPage, keepalivePage, row, cfg)
						if errors.Is(hErr, ErrUserCancelled) {
							userCancelledRetry = true
							break
						}
						if errors.Is(hErr, ErrBrowserClosed) {
							browserClosedDuringRetry = true
							break
						}
						if linkURL != "" {
							harvestedCache[row.Index] = linkURL
							harvestedLinks = append(harvestedLinks, harvestedItem{row.Index, row.Filename, linkURL})
						} else {
							failedRowMessages[row.Index] = "[FAILED - Could not harvest /Link/ URL from row button]"
							failedAgainInThisAttempt++
						}
						renderProgressBarLine(idx+1, len(selectedRows), idx+1)
					}
					fmt.Print("\n")
				} else {
					for _, row := range selectedRows {
						if checkCancelKeyPressed() {
							userCancelledRetry = true
							break
						}
						if isPageClosed(b, activeContainerPage) {
							browserClosedDuringRetry = true
							break
						}
						linkURL, hErr := harvestIntermediateLinkURL(session, b, activeContainerPage, keepalivePage, row, cfg)
						if errors.Is(hErr, ErrUserCancelled) {
							userCancelledRetry = true
							break
						}
						if errors.Is(hErr, ErrBrowserClosed) {
							browserClosedDuringRetry = true
							break
						}
						if linkURL != "" {
							harvestedCache[row.Index] = linkURL
							harvestedLinks = append(harvestedLinks, harvestedItem{row.Index, row.Filename, linkURL})
						} else {
							failedRowMessages[row.Index] = "[FAILED - Could not harvest /Link/ URL from row button]"
							failedAgainInThisAttempt++
						}
					}
				}

				if userCancelledRetry || browserClosedDuringRetry {
					break
				}

				fmt.Println()
				const manualDecryptPageSize = 10
				reqDelay := DefaultRequestDelay
				for i, item := range harvestedLinks {
					if checkCancelKeyPressed() {
						userCancelledRetry = true
						break
					}
					if isPageClosed(b, activeContainerPage) {
						browserClosedDuringRetry = true
						break
					}

					if !isDebug(cfg) && i > 0 && i%manualDecryptPageSize == 0 {
						printAppHeader(
							fmt.Sprintf("App / Container / Retrying Failed (%s)", targetHost),
							true,
							fmt.Sprintf("Retrying %s (%d failed links)...", targetHost, len(selectedRows)),
						)
						renderContainerInfoPanel(containerTitle, 0, 0, targetHost, len(selectedRows), false)
						printCancelTip("Failed Links")
						renderProgressBarLine(len(selectedRows), len(selectedRows), 0)
						fmt.Print("\n\n")
					}

					setWindowTitle(fmt.Sprintf("[%02d/%02d] Retrying %s — %s", i+1, len(harvestedLinks), targetHost, containerTitle))
					finalURL, rErr := resolveLinkSmart(
						session,
						b,
						activeContainerPage,
						workerHolder,
						item.LinkURL,
						item.Filename,
						i+1,
						len(harvestedLinks),
						cfg,
					)
					if errors.Is(rErr, ErrUserCancelled) {
						userCancelledRetry = true
						break
					}
					if errors.Is(rErr, ErrBrowserClosed) {
						browserClosedDuringRetry = true
						break
					}

					if finalURL != "" {
						decryptedRowURLs[item.RowIndex] = finalURL
						delete(failedRowMessages, item.RowIndex)
						recoveredInThisAttempt++
						recoveredForHostInAttempt++
						if len(sessionRecoveredItemsByHost[targetHost]) == 0 {
							sessionRecoveredByHostOrder = append(sessionRecoveredByHostOrder, targetHost)
						}
						sessionRecoveredItemsByHost[targetHost] = append(sessionRecoveredItemsByHost[targetHost], DisplayBatchItem{
							Filename: item.Filename,
							URL:      finalURL,
							Success:  true,
						})
						sessionRecoveredURLs = append(sessionRecoveredURLs, finalURL)
					} else {
						if errors.Is(rErr, ErrNetworkDisconnected) {
							failedRowMessages[item.RowIndex] = "[NETWORK ERROR - Check internet connection]"
						} else {
							failedRowMessages[item.RowIndex] = "[TIMEOUT - Failed to resolve within 20s]"
						}
						failedAgainInThisAttempt++
					}

					if reqDelay > 0 && i < len(harvestedLinks)-1 {
						sleepSteps := int(reqDelay * 20)
						if sleepSteps < 1 {
							sleepSteps = 1
						}
						stepDur := time.Duration(reqDelay*float64(time.Second)) / time.Duration(sleepSteps)
						for s := 0; s < sleepSteps; s++ {
							if checkCancelKeyPressed() {
								userCancelledRetry = true
								break
							}
							time.Sleep(stepDur)
						}
						if userCancelledRetry {
							break
						}
					}
				}
			}

			if recoveredForHostInAttempt > 0 {
				updatedHostsInAttempt = append(updatedHostsInAttempt, targetHost)
				totalHostRows := len(hostsMap[targetHost])
				var cumulativeForHost []ExtractedURL
				for _, r := range hostsMap[targetHost] {
					if u, ok := decryptedRowURLs[r.Index]; ok && u != "" {
						cumulativeForHost = append(cumulativeForHost, ExtractedURL{r.Filename, u})
					}
				}
				_ = saveHostURLs(targetHost, containerTitle, containerURL, cumulativeForHost, cfg)
				decryptedStatus[targetHost] = [2]int{len(cumulativeForHost), totalHostRows}
			}
		}

		if workerHolder.Page != nil {
			safeClosePage(workerHolder.Page)
			workerHolder.Page = nil
		}

		if browserClosedDuringRetry || isPageClosed(b, activeContainerPage) {
			return buildRecoveredBatches(), nil, true
		}

		// If some failed links still remain (Scenario A or B), build feedback banners on Failed Links page
		remFailed, _, _ := countFailedRowsAndHosts(hostList, hostsMap, failedRowMessages)
		if remFailed > 0 {
			if userCancelledRetry {
				statusBanners = append(statusBanners,
					fmt.Sprintf("%s! Retry cancelled by user ([Esc] / [X]).%s", AccentAmber, Reset))
			}
			if recoveredInThisAttempt > 0 {
				if cfg.GetBool("Output", "copy_to_clipboard", false) {
					_ = copyTextToClipboard(strings.Join(sessionRecoveredURLs, "\n"))
				}
				statusBanners = append(statusBanners,
					fmt.Sprintf("%s✓ Recovered %d link(s) for [%s]! Press [C] to copy recovered URL(s).%s",
						Bold+AccentGreen, recoveredInThisAttempt, strings.Join(updatedHostsInAttempt, ", "), Reset))
			}
			if failedAgainInThisAttempt > 0 {
				statusBanners = append(statusBanners,
					fmt.Sprintf("%s! %d retried link(s) failed again. Tip: You can retry again or switch Link Resolution Method to SINGLE TAB in Settings [S].%s",
						AccentCoral, failedAgainInThisAttempt, Reset))
			}
		}
	}

	// User pressed [Esc] to return to Host Selection while some failed links still remain
	var returnBanners []string
	if len(sessionRecoveredURLs) > 0 {
		for _, h := range sessionRecoveredByHostOrder {
			totalHostRows := len(hostsMap[h])
			var cumulativeForHost []ExtractedURL
			for _, r := range hostsMap[h] {
				if u, ok := decryptedRowURLs[r.Index]; ok && u != "" {
					cumulativeForHost = append(cumulativeForHost, ExtractedURL{r.Filename, u})
				}
			}
			_ = saveHostURLs(h, containerTitle, containerURL, cumulativeForHost, cfg)
			decryptedStatus[h] = [2]int{len(cumulativeForHost), totalHostRows}
		}
		remFailed, _, _ := countFailedRowsAndHosts(hostList, hostsMap, failedRowMessages)
		returnBanners = append(returnBanners,
			fmt.Sprintf("%s✓ Recovered %d link(s) (%d failed remaining). Press [C] to copy the %d recovered URL(s) or [V] to view extracted links.%s",
				Bold+AccentGreen, len(sessionRecoveredURLs), remFailed, len(sessionRecoveredURLs), Reset))
	}
	return buildRecoveredBatches(), returnBanners, false
}

// ==============================================================================
// SINGLE CONTAINER WORKFLOW
// ==============================================================================

func processSingleContainer(containerURL string, cfg *AppConfig, session *SessionHolder) string {
	printAppHeader(
		"App / Container / Loading & Security Check",
		!isDebug(cfg),
		"Loading Container...",
	)
	printCancelTip("Home")
	drainKeyboardBuffer()

	b, keepalivePage, err := ensureBrowserSession(session, cfg)
	if err != nil {
		logMsg(fmt.Sprintf("Could not launch browser: %v", err), "ERROR", cfg)
		logMsg("Tip: Make sure another instance of the browser profile isn't already open, or press 'S' to switch browsers.", "WARN", cfg)
		fmt.Printf("\n  %sPress Enter to return to main menu...%s", AccentAmber, Reset)
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		return "NEW_CONTAINER"
	}

	if checkCancelKeyPressed() {
		return "CANCELLED_TO_HOME"
	}

	if pages, err := b.Pages(); err == nil {
		for _, pOld := range pages {
			if pOld.TargetID != keepalivePage.TargetID {
				safeClosePage(pOld)
			}
		}
	}

	session.SetPhase("LOAD_CONTAINER")

	filecryptPage, err := b.Page(proto.TargetCreateTarget{URL: "about:blank"})
	if err != nil {
		safeCloseBrowser(session)
		return "BROWSER_CLOSED"
	}
	attachInitScriptToPage(filecryptPage)

	logMsg(fmt.Sprintf("Opening Container: %s", containerURL), "INFO", cfg)
	navCtx, navCancel := context.WithTimeout(context.Background(), 15*time.Second)
	if _, err := (proto.PageNavigate{URL: containerURL}).Call(filecryptPage.Context(navCtx)); err != nil {
		logMsg(fmt.Sprintf("Initial navigation note: %v", err), "DEBUG", cfg)
	}
	navCancel()

	activeContainerPage, waitErr := waitForTableOrCaptcha(b, keepalivePage, cfg)
	if activeContainerPage == nil {
		if errors.Is(waitErr, ErrUserCancelled) {
			if pages, err := b.Pages(); err == nil {
				for _, pOther := range pages {
					if pOther.TargetID != keepalivePage.TargetID {
						safeClosePage(pOther)
					}
				}
			}
			return "CANCELLED_TO_HOME"
		}
		safeCloseBrowser(session)
		return "BROWSER_CLOSED"
	}

	if pages, err := b.Pages(); err == nil {
		for _, pOther := range pages {
			if pOther.TargetID != activeContainerPage.TargetID && pOther.TargetID != keepalivePage.TargetID {
				safeClosePage(pOther)
			}
		}
	}

	info, err := freezePageAndExtractContainerInfo(activeContainerPage, cfg)
	if err != nil || info == nil {
		logMsg("Could not parse container page!", "ERROR", cfg)
		fmt.Printf("\n  %sPress Enter to return to main menu...%s", AccentAmber, Reset)
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		safeClosePage(activeContainerPage)
		return "NEW_CONTAINER"
	}

	// Pre-decrypt all Click'n'Load (CNL) payloads in memory using native AES-128-CBC
	perPayloadCNLURLs, allCNLURLs := decryptAllContainerCNLPayloads(info.CNLPayloads, cfg)
	isCNLOnlyContainer := false

	if len(info.Rows) == 0 && len(allCNLURLs) > 0 {
		info.Rows = buildRowsFromCNLOnly(allCNLURLs, info.TextOnlyRows, cfg)
		isCNLOnlyContainer = true
	}

	if len(info.Rows) == 0 {
		logMsg("No individual download rows or Click'n'Load payloads found! (This container may only offer a restricted DLC file).", "ERROR", cfg)
		fmt.Printf("\n  %sPress Enter to return to main menu...%s", AccentAmber, Reset)
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		safeClosePage(activeContainerPage)
		return "NEW_CONTAINER"
	}

	containerTitle := info.Title
	rows := info.Rows

	hostsMap := make(map[string][]RowInfo)
	var hostList []string
	for _, r := range rows {
		if _, exists := hostsMap[r.Host]; !exists {
			hostList = append(hostList, r.Host)
		}
		hostsMap[r.Host] = append(hostsMap[r.Host], r)
	}

	// Bind CNL URLs to table row indices strictly where len(cnlURLsForHost) == len(tableRowsForHost)
	var cnlRowURLs map[int]string
	if isCNLOnlyContainer {
		cnlRowURLs = make(map[int]string, len(allCNLURLs))
		for idx, u := range allCNLURLs {
			cnlRowURLs[idx] = u
		}
	} else {
		cnlRowURLs = matchCNLURLsToTableRows(hostList, hostsMap, perPayloadCNLURLs, allCNLURLs, cfg)
	}

	session.SetPhase("IDLE")

	decryptedStatus := make(map[string][2]int)
	decryptedRowURLs := make(map[int]string)
	failedRowMessages := make(map[int]string)
	harvestedCache := make(map[int]string)
	workerHolder := &WorkerHolder{}
	var lastActionBanners []string
	var lastDecryptedBatches []HostBatch

	type hostJob struct {
		Host string
		Rows []RowInfo
	}

	openFailedLinksHelper := func() bool {
		recoveredBatches, retryBanners, browserClosed := showFailedLinksScreen(
			session,
			b,
			activeContainerPage,
			keepalivePage,
			workerHolder,
			containerTitle,
			containerURL,
			len(rows),
			hostList,
			hostsMap,
			cnlRowURLs,
			decryptedRowURLs,
			failedRowMessages,
			harvestedCache,
			decryptedStatus,
			len(cnlRowURLs) > 0 && (cfg.GetBool("Behavior", "instant_cnl", true) || isCNLOnlyContainer),
			cfg,
		)
		if browserClosed {
			return true
		}
		if len(recoveredBatches) > 0 {
			lastDecryptedBatches = recoveredBatches
		}
		if len(retryBanners) > 0 {
			lastActionBanners = retryBanners
		}
		return false
	}

	for !isPageClosed(b, activeContainerPage) {
		session.SetPhase("IDLE")
		activeCNLBadge := len(cnlRowURLs) > 0 && (cfg.GetBool("Behavior", "instant_cnl", true) || isCNLOnlyContainer)

		cumulativeEntries, extractedHosts, _, _ := buildCumulativeExtractedEntries(
			hostList,
			hostsMap,
			decryptedRowURLs,
		)
		totalFailed, failedHosts, failedByHost := countFailedRowsAndHosts(hostList, hostsMap, failedRowMessages)

		lastBatchValidCount := 0
		for _, batch := range lastDecryptedBatches {
			for _, item := range batch.Items {
				if item.Success {
					lastBatchValidCount++
				}
			}
		}

		printAppHeader(
			"App / Container / Host Selection",
			!isDebug(cfg),
			containerTitle,
		)

		renderContainerInfoPanel(containerTitle, len(rows), len(hostsMap), "", 0, activeCNLBadge)

		hasBanner := len(lastActionBanners) > 0
		if hasBanner {
			var bLines []string
			bannerBorder := AccentGreen
			for _, bMsg := range lastActionBanners {
				bLines = append(bLines, "  "+bMsg)
				if strings.Contains(bMsg, AccentCoral) {
					bannerBorder = AccentCoral
				} else if strings.Contains(bMsg, AccentAmber) && bannerBorder != AccentCoral {
					bannerBorder = AccentAmber
				}
			}
			printDismissiblePanel(bLines, "", bannerBorder, 0, 1)
		}

		cols := []tableCol{
			{Header: "Key", Width: 6, Justify: "center", NoWrap: true},
			{Header: "Host Provider", Width: 22, Justify: "left", NoWrap: true},
			{Header: "Total Links", Width: 13, Justify: "left", NoWrap: true},
			{Header: "Availability", Width: 0, Justify: "left", NoWrap: true},
			{Header: "Decryption Status", Width: 24, Justify: "right", NoWrap: true},
		}

		var tblRows []tableRow
		for idx, h := range hostList {
			hRows := hostsMap[h]
			totalH := len(hRows)
			onlineH := 0
			succH := 0
			for _, r := range hRows {
				if r.IsOnline {
					onlineH++
				}
				if u, ok := decryptedRowURLs[r.Index]; ok && u != "" {
					succH++
				}
			}
			offlineH := totalH - onlineH
			failH := len(failedByHost[h])

			var healthStr string
			if offlineH == 0 {
				healthStr = fmt.Sprintf("%s● %d Online%s", AccentGreen, onlineH, Reset)
			} else if onlineH == 0 {
				healthStr = fmt.Sprintf("%s○ %d Offline%s", AccentCoral, offlineH, Reset)
			} else {
				healthStr = fmt.Sprintf("%s● %d Online%s %s/%s %s%d Offline%s",
					AccentGreen, onlineH, Reset, TextMuted, Reset, AccentCoral, offlineH, Reset)
			}

			skipOfflineNow := cfg.GetBool("Behavior", "skip_offline_links", false)
			targetTotalH := totalH
			if skipOfflineNow && onlineH > 0 && succH >= onlineH && failH == 0 {
				targetTotalH = onlineH
			}

			statusBadge := TextMuted + "Pending" + Reset
			if succH >= targetTotalH && targetTotalH > 0 && failH == 0 {
				statusBadge = fmt.Sprintf("%s✓ Decrypted (%d/%d)%s", Bold+AccentGreen, succH, totalH, Reset)
				decryptedStatus[h] = [2]int{succH, targetTotalH}
			} else if succH > 0 && failH > 0 {
				statusBadge = fmt.Sprintf("%s◐ %d/%d%s %s(%d Failed)%s",
					Bold+AccentAmber, succH, totalH, Reset, Bold+AccentCoral, failH, Reset)
				decryptedStatus[h] = [2]int{succH, totalH}
			} else if succH == 0 && failH > 0 {
				statusBadge = fmt.Sprintf("%s✗ 0/%d (%d Failed)%s", Bold+AccentCoral, totalH, failH, Reset)
				decryptedStatus[h] = [2]int{0, totalH}
			} else if succH > 0 {
				statusBadge = fmt.Sprintf("%s◐ Partial (%d/%d)%s", Bold+AccentAmber, succH, totalH, Reset)
				decryptedStatus[h] = [2]int{succH, totalH}
			}

			hostStyle := TextMuted
			if onlineH > 0 {
				hostStyle = Bold + TextMain
			}

			tblRows = append(tblRows, tableRow{Cells: []string{
				fmt.Sprintf("%s[%d]%s", Bold+AccentTeal, idx+1, Reset),
				hostStyle + h + Reset,
				fmt.Sprintf("%s%d links%s", TextMain, totalH, Reset),
				healthStr,
				statusBadge,
			}})
		}

		allDone := len(hostList) > 0
		for _, h := range hostList {
			st, ok := decryptedStatus[h]
			if !ok || st[0] < st[1] {
				allDone = false
				break
			}
		}
		allDoneBadge := ""
		if allDone {
			allDoneBadge = Bold + AccentGreen + "✓ All Complete" + Reset
		}

		tblRows = append(tblRows, tableRow{IsSection: true})
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentGreen + "[A]" + Reset,
			Bold + TextMain + "Decrypt All Hosts" + Reset,
			fmt.Sprintf("%s%d links%s", TextMuted, len(rows), Reset),
			"",
			allDoneBadge,
		}})
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentLavender + "[L]" + Reset,
			TextMain + "Select Specific Links" + Reset,
			fmt.Sprintf("%s%d links%s", TextMuted, len(rows), Reset),
			TextMuted + "Pick specific files (e.g. 1, 3, 4-6)" + Reset,
			"",
		}})
		if totalFailed > 0 {
			fHostWord := "host"
			if len(failedHosts) != 1 {
				fHostWord = "hosts"
			}
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentCoral + "[R]" + Reset,
				Bold + TextMain + "View / Retry Failed Links" + Reset,
				fmt.Sprintf("%s%d failed%s", Bold+AccentCoral, totalFailed, Reset),
				fmt.Sprintf("%sInspect & retry failed links (%d %s)%s", TextMuted, len(failedHosts), fHostWord, Reset),
				"",
			}})
		}
		if len(cumulativeEntries) > 0 {
			hostWord := "host"
			if len(extractedHosts) != 1 {
				hostWord = "hosts"
			}
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentTeal + "[V]" + Reset,
				Bold + TextMain + "View Extracted Links" + Reset,
				fmt.Sprintf("%s%d links%s", TextMuted, len(cumulativeEntries), Reset),
				fmt.Sprintf("%sView decrypted filenames & URLs (%d %s)%s", TextMuted, len(extractedHosts), hostWord, Reset),
				"",
			}})
		}
		if lastBatchValidCount > 0 {
			tblRows = append(tblRows, tableRow{Cells: []string{
				Bold + AccentLavender + "[C]" + Reset,
				TextMain + "Copy Extracted URLs" + Reset,
				fmt.Sprintf("%s%d links%s", TextMuted, lastBatchValidCount, Reset),
				TextMuted + "Copy last extracted URLs to Clipboard" + Reset,
				"",
			}})
		}
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentTeal + "[N]" + Reset,
			TextMain + "New Container URL" + Reset,
			"",
			TextMuted + "Keeps session alive" + Reset,
			"",
		}})
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentAmber + "[O]" + Reset,
			TextMain + "Open Output Folder" + Reset,
			"",
			TextMuted + "View saved .txt files" + Reset,
			"",
		}})
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentMauve + "[S]" + Reset,
			TextMain + "Application Settings" + Reset,
			"",
			TextMuted + "Browser, CNL, Debug, Save/Copy" + Reset,
			"",
		}})
		tblRows = append(tblRows, tableRow{Cells: []string{
			Bold + AccentCoral + "[Q]" + Reset,
			TextMain + "Quit Application" + Reset,
			"",
			"",
			"",
		}})

		hostSelectionTitle := Bold + TextMain + "Host Selection" + Reset + TextMuted + " (Select a host or action)" + Reset
		printPanel(renderTable(cols, tblRows, false, UIWidth-4), hostSelectionTitle, BorderSubtle, 0, 1)

		validKeys := []string{"A", "L"}
		var promptParts []string
		if len(hostList) == 1 {
			promptParts = append(promptParts, "1")
		} else {
			promptParts = append(promptParts, fmt.Sprintf("1-%d", len(hostList)))
		}
		promptParts = append(promptParts, "A", "L")
		if totalFailed > 0 {
			validKeys = append(validKeys, "R")
			promptParts = append(promptParts, "R")
		}
		if len(cumulativeEntries) > 0 {
			validKeys = append(validKeys, "V")
			promptParts = append(promptParts, "V")
		}
		if lastBatchValidCount > 0 {
			validKeys = append(validKeys, "C")
			promptParts = append(promptParts, "C")
		}
		if hasBanner {
			validKeys = append(validKeys, "D")
		}
		validKeys = append(validKeys, "N", "O", "S", "Q")
		promptParts = append(promptParts, "N", "O", "S", "Q")
		promptKeys := strings.Join(promptParts, ", ")

		choice := waitForSingleKey(
			fmt.Sprintf("\n  %sPress key [%s]: %s", AccentTeal, promptKeys, Reset),
			validKeys,
			len(hostList),
			func() bool { return isPageClosed(b, activeContainerPage) },
			false,
		)

		if choice == "" || isPageClosed(b, activeContainerPage) {
			safeCloseBrowser(session)
			return "BROWSER_CLOSED"
		}

		if choice == "D" && hasBanner {
			lastActionBanners = nil
			continue
		} else if choice == "Q" {
			safeCloseBrowser(session)
			return "QUIT_APP"
		} else if choice == "N" {
			safeClosePage(workerHolder.Page)
			safeClosePage(activeContainerPage)
			return "NEW_CONTAINER"
		} else if choice == "R" && totalFailed > 0 {
			if openFailedLinksHelper() {
				safeCloseBrowser(session)
				return "BROWSER_CLOSED"
			}
			continue
		} else if choice == "V" && len(cumulativeEntries) > 0 {
			nextAction := showExtractedLinksScreen(
				b,
				activeContainerPage,
				containerTitle,
				len(rows),
				hostList,
				hostsMap,
				decryptedRowURLs,
				failedRowMessages,
				activeCNLBadge,
				cfg,
			)
			if nextAction == "OPEN_FAILED_LINKS" {
				if openFailedLinksHelper() {
					safeCloseBrowser(session)
					return "BROWSER_CLOSED"
				}
			}
			continue
		} else if choice == "C" && lastBatchValidCount > 0 {
			var urlsToCopy []string
			for _, batch := range lastDecryptedBatches {
				for _, item := range batch.Items {
					if item.Success {
						urlsToCopy = append(urlsToCopy, item.URL)
					}
				}
			}
			if len(urlsToCopy) > 0 && copyTextToClipboard(strings.Join(urlsToCopy, "\n")) {
				lastActionBanners = []string{
					fmt.Sprintf("%s✓ Copied %d decrypted URL(s) from the last batch to Windows Clipboard!%s", Bold+AccentGreen, len(urlsToCopy), Reset),
				}
			} else {
				lastActionBanners = []string{
					fmt.Sprintf("%s! Could not copy URLs to clipboard.%s", AccentCoral, Reset),
				}
			}
			continue
		} else if choice == "O" {
			saveDir := resolveSaveDir(cfg)
			openFolderInExplorer(saveDir)
			lastActionBanners = []string{
				fmt.Sprintf("%s✓ Opened folder in Explorer:%s %s%s%s", AccentGreen, Reset, AccentTeal, saveDir, Reset),
			}
			continue
		} else if choice == "S" {
			interactiveSettingsMenu(cfg, "App / Container")
			continue
		}

		var jobsToProcess []hostJob
		isCustomLinkSelection := false

		if choice == "L" {
			chosenRows, ok := promptIndividualLinkSelection(
				b,
				activeContainerPage,
				containerTitle,
				hostList,
				hostsMap,
				decryptedRowURLs,
				failedRowMessages,
				activeCNLBadge,
				cfg,
			)
			if isPageClosed(b, activeContainerPage) {
				safeCloseBrowser(session)
				return "BROWSER_CLOSED"
			}
			if !ok || len(chosenRows) == 0 {
				continue
			}
			isCustomLinkSelection = true
			groupedByHost := make(map[string][]RowInfo)
			var selectedHostOrder []string
			for _, r := range chosenRows {
				if _, exists := groupedByHost[r.Host]; !exists {
					selectedHostOrder = append(selectedHostOrder, r.Host)
				}
				groupedByHost[r.Host] = append(groupedByHost[r.Host], r)
			}
			for _, h := range selectedHostOrder {
				jobsToProcess = append(jobsToProcess, hostJob{
					Host: h,
					Rows: groupedByHost[h],
				})
			}
		} else if choice == "A" {
			for _, h := range hostList {
				jobsToProcess = append(jobsToProcess, hostJob{
					Host: h,
					Rows: hostsMap[h],
				})
			}
		} else if idx, err := strconv.Atoi(choice); err == nil && idx >= 1 && idx <= len(hostList) {
			h := hostList[idx-1]
			jobsToProcess = []hostJob{{
				Host: h,
				Rows: hostsMap[h],
			}}
		} else {
			lastActionBanners = []string{
				fmt.Sprintf("%s! Invalid key '%s'. Please try again.%s", AccentAmber, choice, Reset),
			}
			continue
		}

		skipOffline := cfg.GetBool("Behavior", "skip_offline_links", false)
		useInstantCNL := cfg.GetBool("Behavior", "instant_cnl", true)
		reqDelay := DefaultRequestDelay
		copyClip := cfg.GetBool("Output", "copy_to_clipboard", false)
		lastActionBanners = nil
		lastDecryptedBatches = nil
		var allBatchURLsForClipboard []string
		failedInThisBatch := 0

		userCancelledBatch := false
		browserClosedDuringBatch := false
		usedCNLInThisBatch := false

		for _, job := range jobsToProcess {
			if userCancelledBatch || browserClosedDuringBatch {
				break
			}
			if isPageClosed(b, activeContainerPage) {
				browserClosedDuringBatch = true
				break
			}

			targetHost := job.Host
			selectedRows := job.Rows

			if skipOffline && !isCustomLinkSelection {
				var filtered []RowInfo
				for _, r := range selectedRows {
					if r.IsOnline {
						filtered = append(filtered, r)
					}
				}
				selectedRows = filtered
				if len(selectedRows) == 0 {
					lastActionBanners = append(lastActionBanners,
						fmt.Sprintf("%s! Skipped [%s] (all links marked Offline).%s", AccentAmber, targetHost, Reset))
					continue
				}
			}

			var extractedForHost []ExtractedURL
			var displayItemsForHost []DisplayBatchItem
			failedForHostInBatch := 0

			// Check if all selected rows for this host can be resolved instantaneously via CNL
			canResolveAllViaCNL := false
			if (useInstantCNL || isCNLOnlyContainer) && len(selectedRows) > 0 {
				allHaveCNL := true
				for _, r := range selectedRows {
					if cnlRowURLs[r.Index] == "" {
						allHaveCNL = false
						break
					}
				}
				canResolveAllViaCNL = allHaveCNL
			}

			if canResolveAllViaCNL {
				// 0.00s Instant CNL Decryption Path (no button clicking or network hops!)
				usedCNLInThisBatch = true
				if isDebug(cfg) {
					logMsg(fmt.Sprintf("Instantly decrypted %d links for [%s] via Click'n'Load (AES-128-CBC)",
						len(selectedRows), targetHost), "SUCCESS", cfg)
				}
				for _, r := range selectedRows {
					finalURL := cnlRowURLs[r.Index]
					decryptedRowURLs[r.Index] = finalURL
					delete(failedRowMessages, r.Index)
					extractedForHost = append(extractedForHost, ExtractedURL{r.Filename, finalURL})
					displayItemsForHost = append(displayItemsForHost, DisplayBatchItem{r.Filename, finalURL, true})
					allBatchURLsForClipboard = append(allBatchURLsForClipboard, finalURL)
				}
			} else if isCNLOnlyContainer && !useInstantCNL {
				lastActionBanners = append(lastActionBanners,
					fmt.Sprintf("%s! [%s] is a CNL-only container without table buttons. Enable [4] Instant CNL Decryption in Settings [S].%s",
						AccentAmber, targetHost, Reset))
				continue
			} else {
				// Standard Manual / Invisible Resolution Path
				printAppHeader(
					fmt.Sprintf("App / Container / Decrypting (%s)", targetHost),
					!isDebug(cfg),
					fmt.Sprintf("Decrypting %s (%d links)...", targetHost, len(selectedRows)),
				)
				renderContainerInfoPanel(containerTitle, 0, 0, targetHost, len(selectedRows), false)
				printCancelTip("Host Selection")
				drainKeyboardBuffer()

				type harvestedItem struct {
					RowIndex int
					Filename string
					LinkURL  string
				}
				var harvestedLinks []harvestedItem

				if !isDebug(cfg) {
					renderProgressBarLine(0, len(selectedRows), 0)
					for idx, row := range selectedRows {
						if checkCancelKeyPressed() {
							userCancelledBatch = true
							break
						}
						if isPageClosed(b, activeContainerPage) {
							browserClosedDuringBatch = true
							break
						}
						if _, alreadyDecrypted := decryptedRowURLs[row.Index]; alreadyDecrypted {
							harvestedLinks = append(harvestedLinks, harvestedItem{row.Index, row.Filename, "CACHED"})
							renderProgressBarLine(idx+1, len(selectedRows), idx+1)
							continue
						}
						linkURL, cached := harvestedCache[row.Index]
						if !cached {
							var hErr error
							linkURL, hErr = harvestIntermediateLinkURL(session, b, activeContainerPage, keepalivePage, row, cfg)
							if errors.Is(hErr, ErrUserCancelled) {
								userCancelledBatch = true
								break
							}
							if errors.Is(hErr, ErrBrowserClosed) {
								browserClosedDuringBatch = true
								break
							}
							if linkURL != "" {
								harvestedCache[row.Index] = linkURL
							} else {
								time.Sleep(200 * time.Millisecond)
							}
						}
						if linkURL != "" {
							harvestedLinks = append(harvestedLinks, harvestedItem{row.Index, row.Filename, linkURL})
						} else {
							failedRowMessages[row.Index] = "[FAILED - Could not harvest /Link/ URL from row button]"
							failedInThisBatch++
							failedForHostInBatch++
							displayItemsForHost = append(displayItemsForHost, DisplayBatchItem{
								row.Filename,
								failedRowMessages[row.Index],
								false,
							})
						}
						renderProgressBarLine(idx+1, len(selectedRows), idx+1)
					}
					fmt.Print("\n")
				} else {
					for _, row := range selectedRows {
						if checkCancelKeyPressed() {
							userCancelledBatch = true
							break
						}
						if isPageClosed(b, activeContainerPage) {
							browserClosedDuringBatch = true
							break
						}
						if _, alreadyDecrypted := decryptedRowURLs[row.Index]; alreadyDecrypted {
							harvestedLinks = append(harvestedLinks, harvestedItem{row.Index, row.Filename, "CACHED"})
							continue
						}
						linkURL, cached := harvestedCache[row.Index]
						if !cached {
							var hErr error
							linkURL, hErr = harvestIntermediateLinkURL(session, b, activeContainerPage, keepalivePage, row, cfg)
							if errors.Is(hErr, ErrUserCancelled) {
								userCancelledBatch = true
								break
							}
							if errors.Is(hErr, ErrBrowserClosed) {
								browserClosedDuringBatch = true
								break
							}
						}
						if linkURL != "" {
							harvestedCache[row.Index] = linkURL
							harvestedLinks = append(harvestedLinks, harvestedItem{row.Index, row.Filename, linkURL})
						} else {
							failedRowMessages[row.Index] = "[FAILED - Could not harvest /Link/ URL from row button]"
							failedInThisBatch++
							failedForHostInBatch++
							displayItemsForHost = append(displayItemsForHost, DisplayBatchItem{
								row.Filename,
								failedRowMessages[row.Index],
								false,
							})
						}
					}
				}

				if userCancelledBatch {
					lastActionBanners = append(lastActionBanners,
						fmt.Sprintf("%s! Decryption cancelled by user ([Esc] / [X]). Returned to Host Selection.%s", AccentAmber, Reset))
					break
				}
				if browserClosedDuringBatch || isPageClosed(b, activeContainerPage) {
					browserClosedDuringBatch = true
					break
				}

				fmt.Println()
				const manualDecryptPageSize = 10
				for i, item := range harvestedLinks {
					if checkCancelKeyPressed() {
						userCancelledBatch = true
						break
					}
					if isPageClosed(b, activeContainerPage) {
						browserClosedDuringBatch = true
						break
					}
					if !isDebug(cfg) && i > 0 && i%manualDecryptPageSize == 0 {
						printAppHeader(
							fmt.Sprintf("App / Container / Decrypting (%s)", targetHost),
							true,
							fmt.Sprintf("Decrypting %s (%d links)...", targetHost, len(selectedRows)),
						)
						renderContainerInfoPanel(containerTitle, 0, 0, targetHost, len(selectedRows), false)
						printCancelTip("Host Selection")
						renderProgressBarLine(len(selectedRows), len(selectedRows), 0)
						fmt.Print("\n\n")
					}
					if cachedFinal, ok := decryptedRowURLs[item.RowIndex]; ok && cachedFinal != "" {
						delete(failedRowMessages, item.RowIndex)
						printResolvedItem(i+1, len(harvestedLinks), item.Filename, cachedFinal, true)
						extractedForHost = append(extractedForHost, ExtractedURL{item.Filename, cachedFinal})
						displayItemsForHost = append(displayItemsForHost, DisplayBatchItem{item.Filename, cachedFinal, true})
						allBatchURLsForClipboard = append(allBatchURLsForClipboard, cachedFinal)
						continue
					}

					setWindowTitle(fmt.Sprintf("[%02d/%02d] Decrypting %s — %s", i+1, len(harvestedLinks), targetHost, containerTitle))
					finalURL, rErr := resolveLinkSmart(
						session,
						b,
						activeContainerPage,
						workerHolder,
						item.LinkURL,
						item.Filename,
						i+1,
						len(harvestedLinks),
						cfg,
					)
					if errors.Is(rErr, ErrUserCancelled) {
						userCancelledBatch = true
						break
					}
					if errors.Is(rErr, ErrBrowserClosed) {
						browserClosedDuringBatch = true
						break
					}
					if finalURL != "" {
						decryptedRowURLs[item.RowIndex] = finalURL
						delete(failedRowMessages, item.RowIndex)
						extractedForHost = append(extractedForHost, ExtractedURL{item.Filename, finalURL})
						displayItemsForHost = append(displayItemsForHost, DisplayBatchItem{item.Filename, finalURL, true})
						allBatchURLsForClipboard = append(allBatchURLsForClipboard, finalURL)
					} else {
						if errors.Is(rErr, ErrNetworkDisconnected) {
							failedRowMessages[item.RowIndex] = "[NETWORK ERROR - Check internet connection]"
						} else {
							failedRowMessages[item.RowIndex] = "[TIMEOUT - Failed to resolve within 20s]"
						}
						failedInThisBatch++
						failedForHostInBatch++
						displayItemsForHost = append(displayItemsForHost, DisplayBatchItem{
							item.Filename,
							failedRowMessages[item.RowIndex],
							false,
						})
					}
					if reqDelay > 0 {
						sleepSteps := int(reqDelay * 20)
						if sleepSteps < 1 {
							sleepSteps = 1
						}
						stepDur := time.Duration(reqDelay*float64(time.Second)) / time.Duration(sleepSteps)
						for s := 0; s < sleepSteps; s++ {
							if checkCancelKeyPressed() {
								userCancelledBatch = true
								break
							}
							time.Sleep(stepDur)
						}
						if userCancelledBatch {
							break
						}
					}
				}
			}

			if len(displayItemsForHost) > 0 {
				lastDecryptedBatches = append(lastDecryptedBatches, HostBatch{
					Host:  targetHost,
					Items: displayItemsForHost,
				})
			}

			if len(extractedForHost) > 0 {
				totalHostRows := len(hostsMap[targetHost])
				var cumulativeForHost []ExtractedURL
				for _, r := range hostsMap[targetHost] {
					if u, ok := decryptedRowURLs[r.Index]; ok && u != "" {
						cumulativeForHost = append(cumulativeForHost, ExtractedURL{r.Filename, u})
					}
				}
				bannerMsg := saveHostURLs(targetHost, containerTitle, containerURL, cumulativeForHost, cfg)
				if bannerMsg != "" {
					lastActionBanners = append(lastActionBanners, bannerMsg)
				}
				decryptedStatus[targetHost] = [2]int{len(cumulativeForHost), totalHostRows}
			} else if !userCancelledBatch && !browserClosedDuringBatch && failedForHostInBatch == 0 {
				lastActionBanners = append(lastActionBanners,
					fmt.Sprintf("%s! No final URLs were extracted for [%s].%s", AccentCoral, targetHost, Reset))
			}

			if userCancelledBatch {
				lastActionBanners = append(lastActionBanners,
					fmt.Sprintf("%s! Decryption cancelled by user ([Esc] / [X]). Returned to Host Selection.%s", AccentAmber, Reset))
				break
			}
		}
		_ = usedCNLInThisBatch

		if copyClip && len(allBatchURLsForClipboard) > 0 {
			if copyTextToClipboard(strings.Join(allBatchURLsForClipboard, "\n")) {
				lastActionBanners = append(lastActionBanners,
					fmt.Sprintf("%s✓ Auto-copied %d decrypted URL(s) to Windows Clipboard!%s", Bold+AccentMauve, len(allBatchURLsForClipboard), Reset))
			}
		}

		if failedInThisBatch > 0 {
			lastActionBanners = append(lastActionBanners,
				fmt.Sprintf("%s! %d link(s) failed or timed out during resolution. Press%s %s[R]%s %sto view & retry failed links.%s",
					AccentCoral, failedInThisBatch, Reset,
					Bold+AccentCoral, Reset,
					AccentCoral, Reset))
		}

		if len(allBatchURLsForClipboard) > 0 {
			lastActionBanners = append(lastActionBanners,
				fmt.Sprintf("%s➔ Press%s %s[V]%s %sto view extracted links or%s %s[C]%s %sto copy the %d URL(s) from this batch to Clipboard.%s",
					TextMuted, Reset,
					Bold+AccentTeal, Reset,
					TextMuted, Reset,
					Bold+AccentLavender, Reset,
					TextMuted, len(allBatchURLsForClipboard), Reset))
		}

		if workerHolder.Page != nil {
			safeClosePage(workerHolder.Page)
			workerHolder.Page = nil
		}

		if browserClosedDuringBatch {
			break
		}
	}

	safeCloseBrowser(session)
	return "BROWSER_CLOSED"
}

// ==============================================================================
// MAIN APPLICATION ENTRYPOINT
// ==============================================================================

func main() {
	initWindowsConsole()
	cleanupOldExecutableArtifact()

	exePath, err := os.Executable()
	if err == nil {
		AppDir = filepath.Dir(exePath)
	} else {
		AppDir, _ = os.Getwd()
	}
	if strings.Contains(strings.ToLower(AppDir), "go-build") {
		AppDir, _ = os.Getwd()
	}

	if userCfgDir, err := os.UserConfigDir(); err == nil && userCfgDir != "" {
		AppDataDir = filepath.Join(userCfgDir, AppDataFolder)
	} else {
		AppDataDir = AppDir
	}
	_ = os.MkdirAll(AppDataDir, 0755)
	ConfigPath = filepath.Join(AppDataDir, "config.ini")

	sessionHolder := &SessionHolder{
		Phase: "LOAD_CONTAINER",
	}
	ActiveSession = sessionHolder

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		exitCleanly()
	}()
	defer func() {
		safeCloseBrowser(sessionHolder)
		cleanupOldExecutableArtifact()
		printGoodbyeMessage()
	}()

	initialCfg := validateAndLoadConfig()
	loadUpdateCacheFromDisk(initialCfg)
	startBackgroundUpdateCheckIfEnabled(initialCfg)

	homeBanner := ""
	homeBannerBorder := AccentAmber
	updateBannerDismissed := false

	for {
		cfg := validateAndLoadConfig()
		if !getUpdateInfo().Checked || getUpdateInfo().LastError != "" {
			startBackgroundUpdateCheckIfEnabled(cfg)
		}
		upInfo := getUpdateInfo()

		printAppHeader("App / Home", !isDebug(cfg), "Home")

		showUpdateBanner := upInfo.Available && !updateBannerDismissed
		if showUpdateBanner {
			renderUpdateNotificationBanner(upInfo)
		}

		hasHomeBanner := homeBanner != ""
		if hasHomeBanner {
			printDismissiblePanel([]string{"  " + homeBanner}, "", homeBannerBorder, 0, 1)
		}

		renderSettingsPreviewPanel(cfg)

		var sessState string
		if isBrowserAlive(sessionHolder) {
			sessState = Bold + AccentGreen + "● Active" + Reset + " " + TextMuted + "(Browser Open — Solved Captchas Remembered)" + Reset
		} else {
			sessState = TextMuted + "○ Standby (Launches when you enter a Container URL)" + Reset
		}

		homeLines := []string{
			TextMuted + "Browser Session:" + Reset + "  " + sessState,
			"",
			"  • Paste a " + Bold + AccentTeal + "Filecrypt Container URL" + Reset + " below and press " + Bold + AccentGreen + "Enter" + Reset,
		}

		if upInfo.Available {
			cmdRow1 := "  • Quick Commands:  " +
				padRight(Bold+AccentMauve+"[S]"+Reset+" Settings", 20) +
				padRight(Bold+AccentAmber+"[O]"+Reset+" Open Saved Folder", 25) +
				Bold + AccentLavender + "[I]" + Reset + " About / License"
			cmdRow2 := strings.Repeat(" ", 21) +
				padRight(Bold+AccentGreen+"[U]"+Reset+" Update App", 20) +
				Bold + AccentCoral + "[Q]" + Reset + " Quit App"
			homeLines = append(homeLines, cmdRow1, cmdRow2)
		} else {
			quickCmdsLine := "  • Quick Commands:  " +
				Bold + AccentMauve + "[S]" + Reset + " Settings    " +
				Bold + AccentAmber + "[O]" + Reset + " Open Saved Folder    " +
				Bold + AccentLavender + "[I]" + Reset + " About / License    " +
				Bold + AccentCoral + "[Q]" + Reset + " Quit App"
			homeLines = append(homeLines, quickCmdsLine)
		}
		homePanelTitle := Bold + TextMain + "Quick Start & Commands" + Reset
		printPanel(homeLines, homePanelTitle, BorderSubtle, 1, 2)

		shownUpdateOnHome := upInfo.Available
		shownVersionOnHome := upInfo.LatestVersion

		promptCmds := "S / O / I / Q"
		instantHomeKeys := []string{"S", "O", "I", "Q"}
		if upInfo.Available {
			promptCmds = "S / O / I / U / Q"
			instantHomeKeys = append(instantHomeKeys, "U")
		}
		if showUpdateBanner || hasHomeBanner {
			instantHomeKeys = append(instantHomeKeys, "D")
		}

		userInp, ok, needRefresh := readTextWithEscOrRefresh(
			fmt.Sprintf("\n  %sContainer URL or Command [%s]: %s", AccentTeal, promptCmds, Reset),
			instantHomeKeys,
			func() bool {
				latest := getUpdateInfo()
				return (!shownUpdateOnHome && latest.Available) ||
					(latest.Available && latest.LatestVersion != shownVersionOnHome)
			},
		)
		if needRefresh {
			continue
		}
		if !ok || userInp == "" {
			continue
		}

		// Refresh upInfo in case the background check completed while the user was typing
		upInfo = getUpdateInfo()

		cmd := strings.ToUpper(userInp)
		if cmd == "D" && (showUpdateBanner || hasHomeBanner) {
			if showUpdateBanner {
				updateBannerDismissed = true
			}
			homeBanner = ""
			continue
		} else if cmd == "Q" {
			break
		} else if cmd == "S" {
			homeBanner = ""
			interactiveSettingsMenu(cfg, "App")
			continue
		} else if cmd == "I" {
			homeBanner = ""
			showAboutLicenseScreen(sessionHolder)
			continue
		} else if cmd == "O" {
			saveDir := resolveSaveDir(cfg)
			openFolderInExplorer(saveDir)
			homeBanner = fmt.Sprintf("%s✓ Opened folder in Explorer:%s %s%s%s", AccentGreen, Reset, AccentTeal, saveDir, Reset)
			homeBannerBorder = AccentGreen
			continue
		} else if cmd == "U" && upInfo.Available {
			homeBanner = ""
			showDedicatedUpdateScreen(sessionHolder, "App")
			continue
		}

		if !strings.HasPrefix(strings.ToLower(userInp), "http://") && !strings.HasPrefix(strings.ToLower(userInp), "https://") {
			userInp = "https://" + userInp
		}

		parsedInp, err := url.Parse(userInp)
		if err != nil || !strings.Contains(parsedInp.Host, ".") || len(parsedInp.Host) < 4 {
			homeBanner = fmt.Sprintf("%s! '%s' is not a valid Container URL or command (%s).%s", AccentAmber, userInp, strings.ReplaceAll(promptCmds, " / ", ", "), Reset)
			homeBannerBorder = AccentAmber
			continue
		}

		homeBanner = ""
		action := processSingleContainer(userInp, cfg, sessionHolder)
		if action == "QUIT_APP" {
			break
		} else if action == "CANCELLED_TO_HOME" {
			homeBanner = fmt.Sprintf("%s! Container loading cancelled by user ([Esc] / [X]).%s", AccentAmber, Reset)
			homeBannerBorder = AccentAmber
		} else if action == "BROWSER_CLOSED" {
			homeBanner = fmt.Sprintf("%s! Browser tab or window was closed. Returned to Home.%s", AccentAmber, Reset)
			homeBannerBorder = AccentAmber
		}
	}
}
