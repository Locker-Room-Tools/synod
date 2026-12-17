# Install and maintain Synod

Synod publishes standalone binaries for macOS, Linux and Windows on arm64 and amd64. To compile a development copy, see [Build from source](../README.md#build-from-source). Development builds report `dev` and cannot update themselves.

## Install a release

If you use the [Codex or Claude Code plugin](plugins.md), skip the standalone installer. The plugin launcher checks for a compatible executable on first use and installs it if missing. Both paths use the same binary and [role catalog](setup.md).

For standalone use, run the command for your platform from any directory. It downloads and runs the installer from this repository's `main` branch. The installer selects the latest stable [GitHub release](https://github.com/Locker-Room-Tools/synod/releases/latest) for amd64 or arm64, checks the binary against `checksums.txt` and refuses to overwrite an existing executable. To upgrade, use [`synod update`](#maintain-an-installation).

**macOS and Linux**

```sh
script=$(curl -fsSL https://raw.githubusercontent.com/Locker-Room-Tools/synod/main/plugins/synod/install.sh) && sh -c "$script"
```

**Windows (PowerShell)**

```powershell
& ([scriptblock]::Create((irm -UseBasicParsing 'https://raw.githubusercontent.com/Locker-Room-Tools/synod/main/plugins/synod/install.ps1')))
```

On macOS and Linux, the installer needs a POSIX shell, `curl`, `link` and either `sha256sum` or `shasum`. On Windows, use Windows PowerShell 5.1 or PowerShell 7+. Keep `.local` and `.local/bin` as ordinary directories. Neither installer edits your shell profile or role catalog.

To review the script before running it, inspect [install.sh](../plugins/synod/install.sh) or [install.ps1](../plugins/synod/install.ps1) in a trusted checkout. From its root, run `sh scripts/install.sh` or `pwsh -File scripts/install.ps1`. The wrappers in `scripts/` require the checkout.

## Configure roles and connect Codex

Create `~/.config/synod/synod.toml` using the [setup guide](setup.md). You can also save the [example catalog](../synod.example.toml) at that path if the file is missing. Replace the sample models with your own choices before connecting.

The commands below verify the installed version, print the catalog path and register one direct Codex connection. If you use the plugin or [another client](agents.md#connect-a-client-directly), skip the last line.

### macOS and Linux

```sh
bin="$HOME/.local/bin/synod"
"$bin" version
"$bin" config path
codex mcp add synod -- "$bin"
```

### Windows (PowerShell 7+)

```powershell
$bin = Join-Path $HOME '.local\bin\synod.exe'
& $bin version
& $bin config path
codex mcp add synod -- $bin
```

Start a new Codex session and ask the lead to call `synod_roles` with `{}`. Check the role names and fallback order against your file.

## Maintain an installation

If `.local/bin` is outside your `PATH`, use `"$HOME/.local/bin/synod"` on macOS and Linux or `& "$HOME\.local\bin\synod.exe"` in PowerShell.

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
