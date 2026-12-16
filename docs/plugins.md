# Install the Synod plugin

The plugin adds the Synod MCP server and delegation skill to Codex or Claude Code. Both clients read the same role catalog. Choose one Synod connection per client.

## Before first use

Create `~/.config/synod/synod.toml`, including on Windows. Use the [setup guide](setup.md) to build your catalog, or copy the [example](../synod.example.toml) if the file is missing and replace its placeholder model names.

Check the package version in the [stable manifest on `main`](https://github.com/Locker-Room-Tools/synod/blob/main/plugins/synod/.codex-plugin/plugin.json) or in the manifest in your local checkout.

- **Packages before `0.1.0` (including `0.0.2`).** [Install Synod](installation.md#install-a-release) and make sure the client can run `synod` from its PATH. In a POSIX shell, run `export PATH="$HOME/.local/bin:$PATH"` before launching the client from that shell. On Windows, include `$HOME\.local\bin` on your user PATH. Verify `synod version` in the client's launch environment. If the client cannot find it, use an [absolute-path MCP registration](agents.md#connect-a-client-directly).
- **Launcher packages (`0.1.0` and later).** A compatible, verified installation is reused at `~/.local/bin/synod` on macOS and Linux or `$HOME\.local\bin\synod.exe` on Windows. With no existing executable, the first MCP connection needs HTTPS access to GitHub Releases to download and verify the native binary. macOS and Linux require a POSIX shell and utilities including `link`, plus `curl` and either `sha256sum` or `shasum`. Windows uses Windows PowerShell 5.1. Supported CPUs are arm64 and amd64. Use ordinary directories for `.local` and `.local/bin`.

If the launcher reports `Unverified Synod`, close clients using it and identify the executable at the reported path. Older installers or updates may leave no matching receipt. Move a known legacy executable out of the managed path and reconnect to install a verified copy. Keep the catalog in place. If you want to keep using a separately managed executable, use a direct MCP registration with its absolute path.

## Install from the stable marketplace

Pin the Synod repository to `main` when adding the marketplace. The repository's default branch is `dev`. Run the commands for your client.

| Client | Add marketplace | Install |
| --- | --- | --- |
| Codex | `codex plugin marketplace add Locker-Room-Tools/synod --ref main` | `codex plugin add synod@synod-local` |
| Claude Code | `claude plugin marketplace add 'Locker-Room-Tools/synod#main'` | `claude plugin install synod@synod-local` |

Start a fresh session in a trusted workspace. Check `codex mcp list` in the shell or `/mcp` inside Claude Code. Ask the agent to call `synod_roles` with `{}` and show the review choices without launching workers.

### Install from a local checkout

Keep the trusted checkout or extracted source directory. From its root, run `codex plugin marketplace add "$PWD"` or `claude plugin marketplace add "$PWD"`, then run the install command from the table. The checked-out package version determines the [first-use prerequisites](#before-first-use).

## Switch an existing client

1. If you directly registered Synod, find the existing entry with `codex mcp get synod` or `claude mcp get synod`. Remove that entry with `codex mcp remove synod` or `claude mcp remove --scope user synod`. Use the original name and, in Claude Code, the original scope if they differ. If the entry used a custom catalog, keep that direct connection or set up your intended roles in the default catalog before switching.
2. If `synod-local` already points to a local directory or a different Git ref, [remove the plugin and marketplace](#uninstall) from that client before adding the new source.
3. [Install the plugin](#install-from-the-stable-marketplace) and reconnect. Verify that only the plugin's Synod server is present.

## Refresh a plugin

Plugin releases and executable releases have independent versions. Each client adopts a plugin promotion when it refreshes. The shared executable can stay at any compatible version at or above the package minimum.

| Client | Refresh an installed plugin from `main` |
| --- | --- |
| Codex | `codex plugin marketplace upgrade synod-local` |
| Claude Code | Run `claude plugin marketplace update synod-local`, then `claude plugin update synod@synod-local`. |

For a local checkout, update the source tree and reinstall the plugin. Start a fresh session after refreshing either client.

## Update the executable

Run `"$HOME/.local/bin/synod" update` on macOS or Linux, or `& "$HOME\.local\bin\synod.exe" update` in PowerShell. Use this command if a launcher reports that the installed version is below its minimum. Reconnect after updating so the client starts the new build.

Updates to an existing executable are explicit by default. On a supporting release, you can separately [opt in to background updates](installation.md#optional-background-updates) in the default catalog. Upgrade past Synod `v0.0.2` before adding the settings.

## Uninstall

Remove the plugin from the client you want to disconnect. Then remove its marketplace if you no longer need it. Start a fresh session.

| Client | Remove plugin | Remove marketplace |
| --- | --- | --- |
| Codex | `codex plugin remove synod@synod-local` | `codex plugin marketplace remove synod-local` |
| Claude Code | `claude plugin uninstall synod@synod-local --scope user` | `claude plugin marketplace remove synod-local` |

For Claude Code, substitute the original scope if you installed at project or local scope. The shared executable, backups and TOML catalog remain available to the other client or to a [direct MCP connection](agents.md#connect-a-client-directly).
