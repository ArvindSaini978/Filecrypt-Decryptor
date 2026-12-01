$ErrorActionPreference = "Stop"

# 1. Clean & create dist folder
Write-Host "[1/7] Cleaning dist folder..."
if (Test-Path dist) { Remove-Item -Recurse -Force dist\* } else { New-Item -ItemType Directory -Path dist | Out-Null }

# 2. Generate Windows Icon & Version Info (.syso) for all 3 architectures
Write-Host "[2/7] Generating Windows icon & version resources (.syso)..."
& "$env:USERPROFILE\go\bin\go-winres.exe" make --arch amd64,386,arm64

# Ensure pure static Go builds
$env:CGO_ENABLED = "0"
$env:GOOS = "windows"

# 3. Build 64-bit (x64) Standalone Executable
Write-Host "[3/7] Building FilecryptDecryptor-x64.exe (amd64)..."
$env:GOARCH = "amd64"
go build -trimpath -ldflags="-w" -o dist\FilecryptDecryptor-x64.exe

# 4. Build 32-bit (x86) Standalone Executable
Write-Host "[4/7] Building FilecryptDecryptor-x86.exe (386)..."
$env:GOARCH = "386"
go build -trimpath -ldflags="-w" -o dist\FilecryptDecryptor-x86.exe

# 5. Build ARM64 (Windows on ARM) Standalone Executable
Write-Host "[5/7] Building FilecryptDecryptor-arm64.exe (arm64)..."
$env:GOARCH = "arm64"
go build -trimpath -ldflags="-w" -o dist\FilecryptDecryptor-arm64.exe

# 6. Reset GOARCH back to default amd64 & clean up temporary .syso files
Write-Host "[6/7] Cleaning temporary .syso files..."
$env:GOARCH = "amd64"
Remove-Item -Force rsrc_windows_*.syso -ErrorAction SilentlyContinue

# 7. Generate SHA256SUMS.txt for all binaries in dist\
Write-Host "[7/7] Generating SHA256SUMS.txt..."
Get-FileHash dist\FilecryptDecryptor-*.exe -Algorithm SHA256 | ForEach-Object { "$($_.Hash.ToLower())  $(Split-Path $_.Path -Leaf)" } | Set-Content dist\SHA256SUMS.txt -Encoding UTF8

# 8. Show final files and sizes!
Get-ChildItem dist | Select-Object Name, @{Name="Size (MB)";Expression={[math]::Round($_.Length / 1MB, 2)}}