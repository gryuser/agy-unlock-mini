$ErrorActionPreference = "Stop"

$Repo = "gryuser/antigravity-unlock-app"
$InstallDir = if ($env:AGY_UNLOCK_INSTALL_DIR) { $env:AGY_UNLOCK_INSTALL_DIR } else { Join-Path $env:LOCALAPPDATA "AgyUnlock" }
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
$ExePath = Join-Path $InstallDir "AgyUnlock.exe"

Write-Host "Fetching latest Agy Unlock release..."
$Release = Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest" -Headers @{ "User-Agent" = "AgyUnlock-Installer" }
$Asset = $Release.assets | Where-Object { $_.name -like "*-win64.exe" } | Select-Object -First 1

if (-not $Asset) {
    throw "Could not find Windows x64 binary in latest release."
}

Write-Host "Downloading $($Asset.name)..."
Invoke-WebRequest -Uri $Asset.browser_download_url -OutFile $ExePath
Write-Host "Installed: $ExePath"
Start-Process -FilePath $ExePath
