#Requires -Version 7.0
$ErrorActionPreference = 'Stop'
if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw 'Use install.sh on macOS and Linux.'
}
$arch = switch ([Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()) {
    'X64' { 'amd64' }
    'Arm64' { 'arm64' }
    default { throw 'Unsupported CPU architecture.' }
}

$dir = Join-Path $env:USERPROFILE '.local/bin'
$target = Join-Path $dir 'synod.exe'
foreach ($parent in @((Join-Path $env:USERPROFILE '.local'), $dir)) {
    $entry = Get-Item -LiteralPath $parent -Force -ErrorAction SilentlyContinue
    if ($entry -and ($entry.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        throw 'Synod installation directories must not be symbolic links.'
    }
}
if (Get-Item -LiteralPath $target -Force -ErrorAction SilentlyContinue) {
    throw "$target already exists. Use synod update for a managed installation."
}

[void][IO.Directory]::CreateDirectory($dir)
$stage = Join-Path $dir ([IO.Path]::GetRandomFileName())
$base = 'https://github.com/Locker-Room-Tools/synod/releases/latest/download'
$asset = "synod-windows-$arch.exe"
$stream = [IO.File]::Open($stage, [IO.FileMode]::CreateNew, [IO.FileAccess]::Write, [IO.FileShare]::None)
try {
    $manifest = (Invoke-WebRequest -Uri "$base/checksums.txt" -TimeoutSec 120).Content
    if ($manifest -is [byte[]]) { $manifest = [Text.Encoding]::UTF8.GetString($manifest) }
    $pattern = '^([0-9a-f]{64})  ' + [regex]::Escape($asset) + '$'
    $entries = @($manifest -split '\r?\n' | Where-Object { $_ -cmatch $pattern })
    if ($entries.Count -ne 1) { throw "Expected one SHA-256 checksum for $asset." }
    $payload = (Invoke-WebRequest -Uri "$base/$asset" -TimeoutSec 120).Content
    if ($payload -isnot [byte[]]) { throw "Invalid release asset for $asset." }
    $stream.Write($payload, 0, $payload.Length)
    $stream.Dispose()
    if ((Get-Item -LiteralPath $stage).Length -eq 0 -or
        (Get-FileHash -LiteralPath $stage -Algorithm SHA256).Hash -ne $entries[0].Substring(0, 64)) {
        throw "Invalid SHA-256 checksum for $asset."
    }
    [IO.File]::Move($stage, $target)
    Write-Output "Installed Synod at $target"
} finally {
    $stream.Dispose()
    [IO.File]::Delete($stage)
}
