#Requires -Version 7.0
$ErrorActionPreference = 'Stop'
$root = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
$previousHome = $env:USERPROFILE
$env:USERPROFILE = $root
$target = Join-Path $root '.local/bin/synod.exe'
$installer = Join-Path $PSScriptRoot 'install.ps1'
$hash = 'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad'
function Invoke-WebRequest($Uri, $TimeoutSec, [switch]$UseBasicParsing) {
    $base = 'https://github.com/Locker-Room-Tools/synod/releases/latest/download/'
    if ($Uri -eq ($base + 'checksums.txt')) {
        return @{ Content = "$hash  synod-windows-amd64.exe`n$hash  synod-windows-arm64.exe" }
    }
    if ($Uri -notin @(($base + 'synod-windows-amd64.exe'), ($base + 'synod-windows-arm64.exe'))) {
        throw 'Unexpected URL'
    }
    return @{ Content = [Text.Encoding]::ASCII.GetBytes($sample) }
}
function Assert-Refusal([string]$Expected) {
    try { & $installer } catch {
        if ($_.Exception.Message.Contains($Expected)) { return }
        throw
    }
    throw "Expected installer failure matching $Expected"
}
try {
    $sample = 'corrupt'
    Assert-Refusal 'Invalid SHA-256'
    if (Test-Path -LiteralPath $target) { throw 'Corrupt install' }
    $sample = 'abc'
    [IO.File]::WriteAllText($target, 'existing')
    Assert-Refusal 'already exists'
    if ([IO.File]::ReadAllText($target) -ne 'existing') { throw 'Overwrote unrelated file' }
    [IO.File]::Delete($target)
    & {
        . (Join-Path $PSScriptRoot '../plugins/synod/install.ps1')
        if ((Get-SynodAsset 'X64') -ne 'synod-windows-amd64.exe') { throw 'Incorrect x64 asset' }
        if ((Get-SynodAsset 'Arm64') -ne 'synod-windows-arm64.exe') { throw 'Incorrect ARM64 asset' }
        try {
            Get-SynodAsset 'X86'
            throw 'Accepted unsupported CPU'
        } catch {
            if (!$_.Exception.Message.Contains('Unsupported CPU')) { throw }
        }
    }
    if ([IO.File]::ReadAllText($target) -ne 'abc') { throw 'Incorrect installation' }
    $receipt = Join-Path (Split-Path $target) ".synod-installed-$hash"
    if (!(Test-Path -LiteralPath $receipt -PathType Leaf)) { throw 'Missing installation receipt' }
    Assert-Refusal 'already exists'
    [IO.File]::WriteAllText($target, 'modified')
    try {
        & (Join-Path $PSScriptRoot '../plugins/synod/install.ps1') -Launch
        throw 'Executed modified file'
    } catch {
        if (!$_.Exception.Message.Contains('Unverified Synod')) { throw }
    }
} finally {
    $env:USERPROFILE = $previousHome
    if (Test-Path -LiteralPath $root) { Remove-Item -LiteralPath $root -Recurse -Force }
}
