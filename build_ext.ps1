param(
    [switch]$Dev,
    [switch]$Xpi
)

$ErrorActionPreference = "Stop"
if ($PSScriptRoot) {
    Set-Location -Path $PSScriptRoot
}

# Support both PowerShell flags (-Dev / -Xpi) and CLI-style flags (--dev / --xpi)
$isDevMode = $Dev.IsPresent -or ($args -contains "--dev") -or ($args -contains "-dev")
$isXpiMode = $Xpi.IsPresent -or ($args -contains "--xpi") -or ($args -contains "-xpi")

if ($isDevMode -and $isXpiMode) {
    throw "Cannot combine --dev and --xpi flags at the same time."
}

$chromeManifestPath  = "browser-extension\manifest.json"
$firefoxManifestPath = "browser-extension\template\manifest.firefox.json"

if (-not (Test-Path $chromeManifestPath)) {
    throw "Chrome manifest not found at: $chromeManifestPath"
}
if (-not (Test-Path $firefoxManifestPath)) {
    throw "Firefox manifest template not found at: $firefoxManifestPath"
}

# Read & verify versions match across Chrome and Firefox manifests
$chromeManifest  = Get-Content $chromeManifestPath -Raw | ConvertFrom-Json
$firefoxManifest = Get-Content $firefoxManifestPath -Raw | ConvertFrom-Json

$ver = $chromeManifest.version
if ($firefoxManifest.version -ne $ver) {
    throw "Version mismatch! Chrome manifest is v$ver but Firefox manifest is v$($firefoxManifest.version)."
}

$pkgFolderName  = "FilecryptDecryptor-Extension"
$chromeZipName  = "$pkgFolderName-v$ver.zip"
$firefoxZipName = "$pkgFolderName-Firefox-v$ver.zip"
$firefoxXpiName = "$pkgFolderName-v$ver.xpi"

Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem

# Helper: Write SHA256SUMS.txt in UTF-8 WITHOUT BOM (compatible with sha256sum -c everywhere)
function Write-Sha256Sums {
    param(
        [string[]]$FilePaths,
        [string]$OutputPath
    )

    $hashLines = Get-FileHash -Path $FilePaths -Algorithm SHA256 | ForEach-Object {
        "$($_.Hash.ToLower())  $(Split-Path $_.Path -Leaf)"
    }

    $resolvedOut = Join-Path (Resolve-Path (Split-Path $OutputPath -Parent)).Path (Split-Path $OutputPath -Leaf)
    $utf8NoBom = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllLines($resolvedOut, [string[]]$hashLines, $utf8NoBom)
}

# Helper: Copy extension source files into a staging folder without touching browser-extension/
function Stage-ExtensionFiles {
    param(
        [string]$TargetDir,
        [ValidateSet("Chrome", "Firefox")]
        [string]$Browser
    )

    if (Test-Path $TargetDir) {
        Remove-Item -Recurse -Force $TargetDir
    }
    New-Item -ItemType Directory -Force -Path $TargetDir | Out-Null

    # Copy all top-level items except README.md, template/, and (for Firefox) Chrome's manifest.json
    $excludeList = @("README.md", "template")
    if ($Browser -eq "Firefox") {
        $excludeList += "manifest.json"
    }

    Get-ChildItem -Path "browser-extension" -Exclude $excludeList | ForEach-Object {
        Copy-Item -Path $_.FullName -Destination $TargetDir -Recurse -Force
    }

    if ($Browser -eq "Firefox") {
        Copy-Item -Path $firefoxManifestPath -Destination (Join-Path $TargetDir "manifest.json") -Force
    }

    if (Test-Path "LICENSE") {
        Copy-Item -Path "LICENSE" -Destination $TargetDir -Force
    }
}

# Helper: Create ZIP archive with forward-slash (/) POSIX paths for Chrome & Firefox AMO compatibility
function New-ExtensionZip {
    param(
        [string]$SourceDir,
        [string]$DestinationZip,
        [string]$TopLevelFolder = ""
    )

    if (Test-Path $DestinationZip) {
        Remove-Item -Force $DestinationZip
    }

    $resolvedSource = (Resolve-Path $SourceDir).Path.TrimEnd('\', '/')
    $zipStream = [System.IO.File]::Open($DestinationZip, [System.IO.FileMode]::Create)
    try {
        $archive = New-Object System.IO.Compression.ZipArchive($zipStream, [System.IO.Compression.ZipArchiveMode]::Create, $false)
        try {
            Get-ChildItem -Path $resolvedSource -Recurse -File | ForEach-Object {
                $relPath = $_.FullName.Substring($resolvedSource.Length + 1).Replace('\', '/')
                $entryPath = if ($TopLevelFolder) { "$TopLevelFolder/$relPath" } else { $relPath }
                [System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile(
                    $archive,
                    $_.FullName,
                    $entryPath,
                    [System.IO.Compression.CompressionLevel]::Optimal
                ) | Out-Null
            }
        } finally {
            $archive.Dispose()
        }
    } finally {
        $zipStream.Dispose()
    }
}

# ==============================================================================
# MODE 1: DEV BUILD (--dev / -Dev)
# ==============================================================================
if ($isDevMode) {
    Write-Host "=== DEV BUILD MODE (v$ver) ===" -ForegroundColor Cyan

    if (-not (Test-Path "dist")) {
        New-Item -ItemType Directory -Path "dist" | Out-Null
    }

    $chromeDevDir  = Join-Path "dist" "chrome-dev"
    $firefoxDevDir = Join-Path "dist" "firefox-dev"

    Write-Host "[1/2] Staging unpacked Chrome dev build -> $chromeDevDir"
    Stage-ExtensionFiles -TargetDir $chromeDevDir -Browser "Chrome"

    Write-Host "[2/2] Staging unpacked Firefox dev build -> $firefoxDevDir"
    Stage-ExtensionFiles -TargetDir $firefoxDevDir -Browser "Firefox"

    Write-Host "`nDev builds ready (source files in browser-extension\ untouched):" -ForegroundColor Green
    Write-Host "  - Firefox (about:debugging -> Load Temporary Add-on): $firefoxDevDir\manifest.json"
    Write-Host "  - Chrome  (chrome://extensions -> Load Unpacked):     $chromeDevDir"
    exit 0
}

# ==============================================================================
# MODE 2: POST-AMO XPI FINALIZER (--xpi / -Xpi)
# ==============================================================================
if ($isXpiMode) {
    Write-Host "=== FINALIZE SIGNED XPI RELEASE (v$ver) ===" -ForegroundColor Cyan

    $chromeZipPath  = Join-Path "dist" $chromeZipName
    $firefoxZipPath = Join-Path "dist" $firefoxZipName
    $firefoxXpiPath = Join-Path "dist" $firefoxXpiName

    if (-not (Test-Path $chromeZipPath)) {
        throw "Chrome release ZIP not found at $chromeZipPath. Run ./build_ext.ps1 first."
    }

    $foundXpis = @(Get-ChildItem -Path "dist" -Filter "*.xpi" -File)
    if ($foundXpis.Count -eq 0) {
        throw "No signed .xpi file found in dist\. Download the signed .xpi from Mozilla AMO, place it in dist\, then re-run ./build_ext.ps1 --xpi."
    }
    if ($foundXpis.Count -gt 1) {
        throw "Multiple .xpi files found in dist\. Keep only the signed v$ver .xpi in dist\ and re-run."
    }

    $sourceXpi = $foundXpis[0]
    if ($sourceXpi.Name -ne $firefoxXpiName) {
        Write-Host "[1/3] Renaming $($sourceXpi.Name) -> $firefoxXpiName..."
        Move-Item -Path $sourceXpi.FullName -Destination $firefoxXpiPath -Force
    } else {
        Write-Host "[1/3] Found $firefoxXpiName..."
    }

    if (Test-Path $firefoxZipPath) {
        Write-Host "[2/3] Removing temporary unsigned AMO ZIP ($firefoxZipName)..."
        Remove-Item -Force $firefoxZipPath
    } else {
        Write-Host "[2/3] Temporary unsigned AMO ZIP already removed."
    }

    Write-Host "[3/3] Updating dist\SHA256SUMS.txt (Chrome ZIP + Signed Firefox XPI)..."
    Write-Sha256Sums -FilePaths @($chromeZipPath, $firefoxXpiPath) -OutputPath "dist\SHA256SUMS.txt"

    Write-Host "`nFinal GitHub Release assets ready in dist\:" -ForegroundColor Green
    Get-ChildItem "dist" -File | Select-Object Name, @{Name="Size (KB)";Expression={[math]::Round($_.Length / 1KB, 2)}}
    exit 0
}

# ==============================================================================
# MODE 3: RELEASE BUILD (DEFAULT)
# ==============================================================================
Write-Host "[1/5] Cleaning dist folder..."
if (Test-Path "dist") {
    Remove-Item -Recurse -Force "dist\*"
} else {
    New-Item -ItemType Directory -Path "dist" | Out-Null
}

$tempRoot        = Join-Path "dist" "_temp_build"
$chromeStageDir  = Join-Path $tempRoot $pkgFolderName
$firefoxStageDir = Join-Path $tempRoot "firefox_root"

# 2. Stage & pack Chrome ZIP (with top-level FilecryptDecryptor-Extension/ folder)
Write-Host "[2/5] Building Chrome package: dist\$chromeZipName (v$ver)..."
Stage-ExtensionFiles -TargetDir $chromeStageDir -Browser "Chrome"
$chromeZipPath = Join-Path "dist" $chromeZipName
New-ExtensionZip -SourceDir $chromeStageDir -DestinationZip $chromeZipPath -TopLevelFolder $pkgFolderName

# 3. Stage & pack unsigned Firefox ZIP (manifest.json at archive root for Mozilla AMO signing)
Write-Host "[3/5] Building unsigned Firefox AMO upload package: dist\$firefoxZipName (v$ver)..."
Stage-ExtensionFiles -TargetDir $firefoxStageDir -Browser "Firefox"
$firefoxZipPath = Join-Path "dist" $firefoxZipName
New-ExtensionZip -SourceDir $firefoxStageDir -DestinationZip $firefoxZipPath -TopLevelFolder ""

# 4. Remove temporary staging directory
Write-Host "[4/5] Cleaning temporary staging files..."
Remove-Item -Recurse -Force $tempRoot

# 5. Generate initial SHA256SUMS.txt (UTF-8 without BOM)
Write-Host "[5/5] Generating dist\SHA256SUMS.txt..."
Write-Sha256Sums -FilePaths @($chromeZipPath, $firefoxZipPath) -OutputPath "dist\SHA256SUMS.txt"

# Show final files and sizes
Get-ChildItem "dist" -File | Select-Object Name, @{Name="Size (KB)";Expression={[math]::Round($_.Length / 1KB, 2)}}

Write-Host "`nNext step for Firefox Release:" -ForegroundColor Yellow
Write-Host "  1. Upload dist\$firefoxZipName to Mozilla AMO for self-distribution signing."
Write-Host "  2. Drop the signed .xpi into dist\ and run: ./build_ext.ps1 --xpi"