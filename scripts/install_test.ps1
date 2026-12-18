#Requires -Version 7.0
$ErrorActionPreference = 'Stop'
$root = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
$previousHome = $env:USERPROFILE
$env:USERPROFILE = $root
$target = Join-Path $root '.local/bin/synod.exe'
$installer = Join-Path $PSScriptRoot 'install.ps1'
$package = Join-Path $PSScriptRoot '../plugins/synod/install.ps1'
$bin = Split-Path $target
$config = Join-Path $root '.config/synod/synod.toml'
[void][IO.Directory]::CreateDirectory((Split-Path $config))
[IO.File]::WriteAllText($config, 'preserve')
$hash = 'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad'
function Invoke-RestMethod([switch]$UseBasicParsing, [string]$Uri) {
    if ($Uri -cne 'https://synod.lockertools.org/install.ps1') { throw "Unexpected URL $Uri" }
    return [IO.File]::ReadAllText($package)
}
function Invoke-WebRequest($Uri, $TimeoutSec, [switch]$UseBasicParsing) {
    $base = 'https://github.com/Locker-Room-Tools/synod/releases/latest/download/'
    if ($Uri -eq ($base + 'checksums.txt')) {
        return @{ Content = "$hash  synod-windows-amd64.exe`n$hash  synod-windows-arm64.exe" }
    }
    if ($Uri -notin @(($base + 'synod-windows-amd64.exe'), ($base + 'synod-windows-arm64.exe'))) {
        throw 'Unexpected URL'
    }
    if ($transfer -eq 'interrupt') { throw 'Transfer interrupted' }
    if ($transfer -eq 'collision') {
        [void](New-Item -ItemType Junction -Path $target -Target $unrelated)
    }
    if ($client) {
        [IO.File]::WriteAllText((Join-Path $root "$client.ready"), '')
        $deadline = [DateTime]::UtcNow.AddSeconds(15)
        while (!(Test-Path (Join-Path $root 'one.ready')) -or !(Test-Path (Join-Path $root 'two.ready'))) {
            if ([DateTime]::UtcNow -gt $deadline) { throw 'Both clients did not reach the download' }
            Start-Sleep -Milliseconds 100
        }
        return @{ Content = [IO.File]::ReadAllBytes($binary) }
    }
    return @{ Content = $sample }
}
function Assert-Refusal([string]$Expected, [switch]$Launch) {
    $output = [Collections.Generic.List[object]]::new()
    try {
        & {
            if ($Launch) { & $package -Launch } else { & $installer }
        } | ForEach-Object { $output.Add($_) }
    } catch {
        if ($_.Exception.Message.Contains($Expected) -and $output.Count -eq 0) { return }
        throw
    }
    throw "Expected installer failure matching $Expected"
}
$jobs = @()
try {
    $transfer = 'interrupt'
    Assert-Refusal 'Transfer interrupted'
    if (Get-ChildItem -LiteralPath $bin -Force) { throw 'Interrupted transfer left files' }
    $transfer = 'collision'
    $sample = [Text.Encoding]::ASCII.GetBytes('abc')
    $unrelated = Join-Path $root 'unrelated'
    [void][IO.Directory]::CreateDirectory($unrelated)
    Assert-Refusal 'already exists'
    Assert-Refusal 'Unsafe Synod executable' -Launch
    if ((Get-ChildItem -LiteralPath $unrelated -Force) -or
        !((Get-Item -LiteralPath $target).Attributes.HasFlag([IO.FileAttributes]::ReparsePoint))) {
        throw 'Installer changed the junction or its contents'
    }
    [IO.Directory]::Delete($target)
    if (Get-ChildItem -LiteralPath $bin -Force) { throw 'Unsafe install left files' }
    $transfer = $null
    $sample = [Text.Encoding]::ASCII.GetBytes('corrupt')
    Assert-Refusal 'Invalid SHA-256'
    if (Test-Path -LiteralPath $target) { throw 'Corrupt install' }
    [IO.File]::WriteAllText($target, 'existing')
    Assert-Refusal 'already exists'
    if ([IO.File]::ReadAllText($target) -ne 'existing') { throw 'Overwrote unrelated file' }
    [IO.File]::Delete($target)

    $fixtureSource = Join-Path $root 'fixture.go'
    $binary = Join-Path $root 'fixture.exe'
    @'
package main

import (
    "fmt"
    "os"
    "path/filepath"
)

func main() {
    switch os.Args[1] {
    case "version":
        fmt.Println("v0.10.0")
    case "--compact":
        marker := filepath.Join(os.Getenv("USERPROFILE"), os.Getenv("SYNOD_TEST_CLIENT") + ".launched")
        if err := os.WriteFile(marker, nil, 0600); err != nil {
            panic(err)
        }
    default:
        os.Exit(1)
    }
}
'@ | Set-Content -LiteralPath $fixtureSource
    go build -o $binary $fixtureSource
    if ($LASTEXITCODE -ne 0) { throw 'Failed to build the bootstrap fixture' }

    $hash = (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
    $sample = [IO.File]::ReadAllBytes($binary)
    Push-Location $root
    try {
        $summary = & {
            & ([scriptblock]::Create((irm -UseBasicParsing 'https://synod.lockertools.org/install.ps1')))
        }
        if ($summary[0] -notlike 'Installed Synod v0.10.0*SHA-256 verified*' -or
            $summary -notcontains "Configuration: $config") { throw "Unexpected output: $summary" }
    } finally {
        Pop-Location
    }
    if ((Get-FileHash -LiteralPath $target).Hash -ne $hash) { throw 'Incorrect standalone installation' }
    [IO.File]::Delete($target)
    [IO.File]::Delete((Join-Path $bin ".synod-installed-$hash"))

    & {
        . $package
        if ((Get-SynodAsset 'X64') -ne 'synod-windows-amd64.exe') { throw 'Incorrect x64 asset' }
        if ((Get-SynodAsset 'Arm64') -ne 'synod-windows-arm64.exe') { throw 'Incorrect ARM64 asset' }
        try {
            Get-SynodAsset 'X86'
            throw 'Accepted unsupported CPU'
        } catch {
            if (!$_.Exception.Message.Contains('Unsupported CPU')) { throw }
        }
    }
    if ((Get-FileHash -LiteralPath $target).Hash -ne $hash) { throw 'Incorrect installation' }
    $receipt = Join-Path (Split-Path $target) ".synod-installed-$hash"
    if (!(Test-Path -LiteralPath $receipt -PathType Leaf) -or (Get-Item -LiteralPath $receipt).Length -ne 0) {
        throw 'Missing or invalid installation receipt'
    }
    Assert-Refusal 'already exists'
    [IO.File]::WriteAllText($target, 'modified')
    Assert-Refusal 'Unverified Synod' -Launch
    [IO.File]::Move($target, "$target.legacy")

    $mock = ${function:Invoke-WebRequest}.ToString()
    foreach ($client in @('one', 'two')) {
        $jobs += Start-Job -ArgumentList $package, $root, $client, $binary, $mock -ScriptBlock {
            param($package, $root, $client, $binary, $mock)
            $ErrorActionPreference = 'Stop'
            $env:USERPROFILE = $root
            $env:SYNOD_TEST_CLIENT = $client
            $hash = (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
            Set-Item Function:\Invoke-WebRequest ([scriptblock]::Create($mock))
            & $package -Launch
        }
    }
    $jobs | Wait-Job -Timeout 30 | Out-Null
    $jobs | Receive-Job
    foreach ($client in @('one', 'two')) {
        if (!(Test-Path (Join-Path $root "$client.launched"))) { throw "Client $client did not start Synod" }
    }
    $digest = (Get-FileHash -LiteralPath $target -Algorithm SHA256).Hash
    if ($digest -ne (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash -or
        !(Test-Path (Join-Path $bin ".synod-installed-$($digest.ToLowerInvariant())")) -or
        [IO.File]::ReadAllText("$target.legacy") -ne 'modified' -or
        [IO.File]::ReadAllText($config) -ne 'preserve') {
        throw 'Migration did not preserve the old executable and config or verify the replacement'
    }
} finally {
    if ($jobs) { $jobs | Remove-Job -Force }
    $env:USERPROFILE = $previousHome
    if (Test-Path -LiteralPath $root) { Remove-Item -LiteralPath $root -Recurse -Force }
}
