$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$Dist = Join-Path $Root "dist\windows"
$AppVersion = "0.3.3"
New-Item -ItemType Directory -Force -Path $Dist | Out-Null

Write-Host "1. Testing Go core, daemon & desktop..."
Push-Location (Join-Path $Root "core")
go test ./...
if ($LASTEXITCODE -ne 0) { throw "core tests failed" }
Pop-Location
Push-Location (Join-Path $Root "daemon")
go test ./...
if ($LASTEXITCODE -ne 0) { throw "daemon tests failed" }
Pop-Location
Push-Location (Join-Path $Root "desktop")
go test ./...
if ($LASTEXITCODE -ne 0) { throw "desktop tests failed" }
Pop-Location

Write-Host "2. Building lagging-vpnd.exe (-trimpath -buildvcs=false)..."
Push-Location (Join-Path $Root "daemon")
go build -trimpath -buildvcs=false -ldflags="-s -w" -o (Join-Path $Dist "lagging-vpnd.exe") .
if ($LASTEXITCODE -ne 0) { throw "lagging-vpnd.exe build failed" }
Pop-Location

Write-Host "3. Building LaggingVPN.exe (Wails v2, -trimpath -buildvcs=false)..."
$prevGoFlags = $env:GOFLAGS
$env:GOFLAGS = "-buildvcs=false"
try {
    Push-Location (Join-Path $Root "desktop")
    wails build -trimpath -o "LaggingVPN.exe"
    if ($LASTEXITCODE -ne 0) { throw "wails build failed" }
    Copy-Item (Join-Path $Root "desktop\build\bin\LaggingVPN.exe") (Join-Path $Dist "LaggingVPN.exe") -Force
    Pop-Location
} finally {
    if ($null -eq $prevGoFlags) {
        Remove-Item Env:GOFLAGS -ErrorAction SilentlyContinue
    } else {
        $env:GOFLAGS = $prevGoFlags
    }
}

Write-Host "3.5. Running binary OPSEC / leak gate..."
$ForbiddenTokens = @(
    "C:/Users",
    "C:\Users",
    "D:/project",
    "D:\project",
    "LENOVO",
    "vcs.revision",
    "MSRewardsHelper",
    "YOUR_ORACLE",
    "YOUR_AZURE",
    "YOUR_REWARD"
)
foreach ($binName in @("LaggingVPN.exe", "lagging-vpnd.exe")) {
    $binPath = Join-Path $Dist $binName
    $bytes = [System.IO.File]::ReadAllBytes($binPath)
    $text = [System.Text.Encoding]::ASCII.GetString($bytes)
    foreach ($tok in $ForbiddenTokens) {
        $matches = [regex]::Matches($text, [regex]::Escape($tok), [System.Text.RegularExpressions.RegexOptions]::IgnoreCase)
        if ($matches.Count -gt 0) {
            throw "OPSEC leak gate FAILED: found '$tok' ($($matches.Count)x) inside $binPath"
        }
    }
}
Write-Host "  OPSEC leak gate passed (0 leaked paths/internal tokens)."

Write-Host "4. Building NSIS installer..."
$InstallerDir = Join-Path $Root "dist\installer"
New-Item -ItemType Directory -Force -Path $InstallerDir | Out-Null

$MakeNsis = Get-Command makensis -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source
if (-not $MakeNsis) {
    $DefaultNsis = "C:\Program Files (x86)\NSIS\makensis.exe"
    if (Test-Path $DefaultNsis) {
        $MakeNsis = $DefaultNsis
    } else {
        throw "makensis.exe not found in PATH or '$DefaultNsis'. Please install NSIS 3.x."
    }
}

$RequiredFiles = @("LaggingVPN.exe", "lagging-vpnd.exe", "sing-box.exe", "wintun.dll")
foreach ($f in $RequiredFiles) {
    $p = Join-Path $Dist $f
    if (-not (Test-Path $p)) {
        throw "Missing required binary for NSIS packaging: $p"
    }
}

& $MakeNsis (Join-Path $Root "scripts\LaggingVPN.nsi")
if ($LASTEXITCODE -ne 0) {
    throw "NSIS build failed with exit code $LASTEXITCODE"
}

Write-Host "5. Generating SHA-256 checksum (no release publishing)..."
$SetupFile = Join-Path $InstallerDir "LaggingVPN-Setup-$AppVersion.exe"
$Hash = (Get-FileHash -Path $SetupFile -Algorithm SHA256).Hash.ToLower()
"$Hash  LaggingVPN-Setup-$AppVersion.exe" | Set-Content -Path (Join-Path $InstallerDir "SHA256SUMS.txt") -Encoding ASCII

Write-Host "Done: local installer and checksum; no signed release manifest or upload."
