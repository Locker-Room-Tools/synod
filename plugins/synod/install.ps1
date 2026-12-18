#Requires -Version 5.1
param([switch]$Launch)
$ProgressPreference = 'SilentlyContinue'
$ErrorActionPreference = 'Stop'
if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw 'Use install.sh on macOS and Linux.'
}
function Get-SynodAsset([string]$Architecture) {
    switch ($Architecture) {
        'X64' { 'synod-windows-amd64.exe' }
        'Arm64' { 'synod-windows-arm64.exe' }
        default { throw 'Unsupported CPU architecture.' }
    }
}

$asset = Get-SynodAsset ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString())

$dir = Join-Path $env:USERPROFILE '.local/bin'
$target = Join-Path $dir 'synod.exe'
function Assert-InstallationDirectory {
    foreach ($parent in @((Join-Path $env:USERPROFILE '.local'), $dir)) {
        $entry = Get-Item -LiteralPath $parent -Force -ErrorAction SilentlyContinue
        if ($entry -and ($entry.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
            throw 'Synod installation directories must not be symbolic links.'
        }
    }
}
Assert-InstallationDirectory

function Test-Receipt([string]$Path) {
    $file = Get-Item -LiteralPath $Path -Force -ErrorAction SilentlyContinue
    return ($file -is [IO.FileInfo] -and !($file.Attributes -band [IO.FileAttributes]::ReparsePoint) -and $file.Length -eq 0)
}

function Start-Synod {
    $file = Get-Item -LiteralPath $target -Force
    if ($file -isnot [IO.FileInfo] -or ($file.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        throw "Unsafe Synod executable: $target"
    }
    $digest = (Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash.ToLowerInvariant()
    if (!(Test-Receipt (Join-Path $dir ".synod-installed-$digest"))) {
        throw "Unverified Synod at $target. Move it aside and reinstall from a trusted release."
    }
    $minimum = [IO.File]::ReadAllText((Join-Path $PSScriptRoot 'minimum-version')).Trim()
    $current = & $target version
    $stable = '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
    if ($LASTEXITCODE -ne 0 -or $current -isnot [string] -or $current -cnotmatch $stable -or
        $minimum -cnotmatch $stable -or [version]$current.Substring(1) -lt [version]$minimum.Substring(1)) {
        throw "Synod $minimum or newer required. Run & '$target' update and reconnect."
    }

    # Let the server inherit raw handles. PowerShell's text pipeline can change MCP data.
    $start = [Diagnostics.ProcessStartInfo]::new($target, '--compact')
    $start.UseShellExecute = $false
    $server = [Diagnostics.Process]::Start($start)
    $server.WaitForExit()
    exit $server.ExitCode
}

if (Get-Item -LiteralPath $target -Force -ErrorAction SilentlyContinue) {
    if ($Launch) { Start-Synod }
    throw "$target already exists. Use synod update for a managed installation."
}

[void][IO.Directory]::CreateDirectory($dir)
$stage = Join-Path $dir ".synod-install-$([guid]::NewGuid().ToString('N'))"
$lock = Join-Path $dir '.synod-maintenance.lock'
[void][IO.Directory]::CreateDirectory($stage)
$base = 'https://github.com/Locker-Room-Tools/synod/releases/latest/download'
try {
    $manifest = (Invoke-WebRequest -UseBasicParsing -Uri "$base/checksums.txt" -TimeoutSec 120).Content
    if ($manifest -is [byte[]]) { $manifest = [Text.Encoding]::UTF8.GetString($manifest) }
    $pattern = '^([0-9a-f]{64})  ' + [regex]::Escape($asset) + '$'
    $entries = @($manifest -split '\r?\n' | Where-Object { $_ -cmatch $pattern })
    if ($entries.Count -ne 1) { throw "Expected one SHA-256 checksum for $asset." }
    $payload = (Invoke-WebRequest -UseBasicParsing -Uri "$base/$asset" -TimeoutSec 120).Content
    if ($payload -isnot [byte[]]) { throw "Invalid release asset for $asset." }
    Assert-InstallationDirectory
    $binary = Join-Path $stage 'synod.exe'
    [IO.File]::WriteAllBytes($binary, $payload)
    $digest = (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($payload.Length -eq 0 -or $digest -cne $entries[0].Substring(0, 64)) {
        throw "Invalid SHA-256 checksum for $asset."
    }

    # Moving the staging directory reserves the same lock as the updater.
    for ($attempt = 0; ; $attempt++) {
        try {
            [IO.Directory]::Move($stage, $lock)
            $stage = $lock
            break
        } catch [IO.IOException] {
            $entry = Get-Item -LiteralPath $lock -Force -ErrorAction SilentlyContinue
            if ($attempt -ge 15 -or ($entry -and ($entry -isnot [IO.DirectoryInfo] -or
                ($entry.Attributes -band [IO.FileAttributes]::ReparsePoint)))) {
                throw "Cannot lock Synod installation at $lock. Retry after installation or maintenance finishes."
            }
            Start-Sleep -Milliseconds 200
        }
    }

    # A previous installer may have finished while this download was in flight.
    if (Get-Item -LiteralPath $target -Force -ErrorAction SilentlyContinue) {
        if (!$Launch) { throw "$target already exists. Use synod update for a managed installation." }
    } else {
        if (!$Launch) {
            $version = & (Join-Path $stage 'synod.exe') version
            if ($LASTEXITCODE -ne 0) { throw 'Cannot read the Synod version.' }
        }
        $receipt = Join-Path $dir ".synod-installed-$digest"
        $createdReceipt = $false
        try {
            [IO.File]::Open($receipt, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write, [IO.FileShare]::Read).Dispose()
            $createdReceipt = $true
        } catch [IO.IOException] {
            if (!(Test-Receipt $receipt)) { throw }
        }
        try {
            [IO.File]::Move((Join-Path $stage 'synod.exe'), $target)
        } catch {
            if ($createdReceipt) { [IO.File]::Delete($receipt) }
            throw
        }
    }
} finally {
    [IO.File]::Delete((Join-Path $stage 'synod.exe'))
    [IO.Directory]::Delete($stage)
}
if ($Launch) { Start-Synod }
Write-Output "Installed Synod $version at $target (SHA-256 verified)"
if ((Get-Command synod -ErrorAction SilentlyContinue).Source -eq $target) {
    Write-Output 'Synod is available on PATH.'
} else {
    Write-Output 'To use this installation in your current shell, run:'
    Write-Output '$env:Path = "$HOME\.local\bin;$env:Path"'
}
Write-Output "Configuration: $env:USERPROFILE\.config\synod\synod.toml"
