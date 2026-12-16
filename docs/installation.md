# Install and maintain Synod

Synod publishes standalone binaries for macOS, Linux and Windows on arm64 and amd64. To compile a development copy, see [Build from source](../README.md#build-from-source). Development builds report `dev` and cannot update themselves.

## Install a release

Download **Source code (zip)** from the [latest GitHub release](https://github.com/Locker-Room-Tools/synod/releases/latest) and extract it, or use a trusted checkout. From the project root, run the installer for your platform. It downloads the latest stable binary and `checksums.txt`, verifies the SHA-256 digest and refuses to overwrite an existing destination.

| Platform | Command | Installed path |
| --- | --- | --- |
| macOS or Linux, arm64 or amd64 | `sh scripts/install.sh` | `~/.local/bin/synod` |
| Windows, arm64 or amd64, PowerShell 7+ | `pwsh -File scripts/install.ps1` | `$HOME\.local\bin\synod.exe` |

The shell script requires curl and either sha256sum or shasum. Use ordinary directories for `.local` and `.local/bin`. The scripts leave your shell profile and configuration alone.

The entry points above use the installers bundled under `plugins/synod/`. Keep the source tree together. Starting with plugin 0.1.0, you may also [let the plugin install the executable](../plugins/synod/README.md) after configuring roles.

## Configure roles and connect Codex

Run the commands for your platform from the same directory. They print the installed version, copy [synod.example.toml](../synod.example.toml) only if the configuration is missing, and register the installed binary with Codex. For the [local plugin](../plugins/synod/README.md) or [Claude Code](agents.md), skip the last `codex mcp add` line and follow the linked setup instead.

### macOS and Linux

```sh
bin="$HOME/.local/bin/synod"
"$bin" version
config=$("$bin" config path)
mkdir -p "$(dirname "$config")"
cp -n synod.example.toml "$config"
codex mcp add synod -- "$bin"
```

### Windows (PowerShell 7+)

```powershell
$bin = Join-Path $HOME '.local\bin\synod.exe'
& $bin version
$config = & $bin config path
if (-not (Test-Path -LiteralPath $config)) {
    [IO.Directory]::CreateDirectory((Split-Path -Parent $config)) | Out-Null
    [IO.File]::Copy((Resolve-Path .\synod.example.toml).Path, $config)
}
codex mcp add synod -- $bin
```

Edit `$config` to replace the example models with your own choices. Start a new Codex session and ask the lead to call `synod_roles` with `{}`. Check the role names and fallback order against your file.

## Maintain an installation

Use the full path from the table if the directory is outside your shell's search path.

- `synod version` prints the running build version without opening the configuration.
- `synod update` checks GitHub for a newer stable release, verifies the download and saves the previous binary under `~/.local/bin/.synod-backups/`. Restart the MCP server through the client to run the new binary.
- `synod cleanup` removes all verified inactive backups, including the rollback copy. Run it only when you no longer need that copy.

On MCP startup, a managed stable release makes one offline cleanup attempt in the background. It keeps the highest verified version below the running version. For example, when running `v1.9.0` with backups of `v1.8.9` and `v1.8.10`, Synod keeps `v1.8.10`. A busy installation or locked file can wait until the next start. No scheduler runs between sessions.

Cleanup checks the ownership marker and SHA-256 digest before deleting a backup. It skips unrelated files, symbolic links and modified binaries. Development builds and copies outside the managed installation skip automatic cleanup.

If activation fails because the executable is locked, close clients running Synod and retry. A checksum downloaded alongside the binary detects transfer errors. It cannot establish trust in the release publisher.

## Optional background updates

Background updates are off by default. **Upgrade Synod before adding this section.** Versions through v0.0.2 reject the new table. To opt in on a supporting release, add the following to `~/.config/synod/synod.toml` and restart the MCP server.

```toml
[updates]
enabled = true
interval = "24h"
```

A managed stable executable checks for a newer stable GitHub Release once at startup if the interval has elapsed. The default interval is 24 hours. Use a positive Go duration such as `30m` or `48h`. Only the default configuration can authorize updates. Passing `--config` disables the check even if it points to the same file. Role lookups and `synod reload` never schedule checks.

Clients sharing the installation coordinate through `.synod-update-attempt` beside the executable. It records the attempt time, including failed attempts. A check runs in the background for at most 90 seconds of network time. Stopping the server cancels pending requests. The current session keeps using its original build. A successful update uses the same checksum verification and rollback process as the explicit command and takes effect on the next launch.

If GitHub is unavailable or replacement is blocked, the server can still serve roles. Run `synod update` to retry immediately. To disable future background checks, remove the table or set `enabled = false` and restart the server. Offline backup cleanup remains enabled.
