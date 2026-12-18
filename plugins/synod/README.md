# Synod for Codex and Claude Code

Both plugins register one local MCP server and share the [delegation skill](skills/delegate/SKILL.md). The lead reads the catalog before selecting a model for authorized work. The plugin cannot grant permission or start workers.

## Before you connect

1. Configure roles in `~/.config/synod/synod.toml`. If the file is missing, copy [the example](../../synod.example.toml) there and replace the example models. An existing catalog is left alone.
2. Use one connection per client. Remove a duplicate direct MCP registration before enabling the plugin.
3. Keep the trusted checkout or extracted source directory for a local marketplace. Run the commands below from its root.

Plugin versions 0.1.0 and later use the shared executable at `~/.local/bin/synod` (`synod.exe` on Windows). The launcher checks its [minimum server version](minimum-version). On a clean machine it downloads one native binary and its checksum manifest from GitHub Releases. Allow time for both downloads on first use. Later launches verify the local file offline. The client does not need Synod on PATH.

macOS and Linux require a POSIX shell, curl and sha256sum or shasum. Windows uses a command shim and Windows PowerShell. If your client cannot run the launcher or policy prevents script execution, use [direct registration](../../docs/agents.md#connect-a-client-directly).

### Existing installation

The launcher expects an empty `.synod-installed-<SHA256>` file beside the executable. The [installer and updater](../../SECURITY.md#plugin-bootstrap) record the digest after verification. If you see `Unverified Synod`, stop clients and inspect the file at the reported path. Keep a backup of any older executable you recognize outside the managed path, then reconnect to install a verified copy. Never remove an unfamiliar file to make room. You can keep an independently managed installation and register its absolute path directly instead.

Versions through v0.0.2 do not write receipts during self-update. If an older updater replaced the binary, repeat the migration above. A missing catalog is a separate problem. Create the catalog and reconnect without reinstalling.

### Codex

```sh
codex plugin marketplace add "$PWD"
codex plugin add synod@synod-local
codex mcp list
```

Look for the enabled Synod server in the client. In a fresh session ask Codex to use the Synod delegate skill to show the review choices without launching an agent.

### Claude Code

```sh
claude plugin marketplace add "$PWD"
claude plugin install synod@synod-local
claude plugin details synod@synod-local
```

After restarting Claude Code, check `/mcp` and try `/synod:delegate Show review choices without starting a worker`. The plugin includes one skill and one MCP server.

## Maintenance

- Run `~/.local/bin/synod reload` after editing the catalog. In PowerShell use `& "$HOME\.local\bin\synod.exe" reload`.
- Use the shared [updater](../../docs/installation.md#maintain-an-installation) to change the binary. If a plugin requires a newer release, run the indicated update command and reconnect. Changing a plugin never downgrades Synod.
- For a local checkout, refresh the source and reinstall the plugin. For a Git marketplace, refresh the marketplace and the installed package in your client. Reconnect after the update.
- Removing either plugin leaves the shared executable and catalog available to the other client. Remove the marketplace only if it is no longer needed.

| Client | Remove plugin | Remove marketplace |
| --- | --- | --- |
| Codex | `codex plugin remove synod@synod-local` | `codex plugin marketplace remove synod-local` |
| Claude Code | `claude plugin uninstall synod@synod-local` | `claude plugin marketplace remove synod-local` |

See the [Codex plugin guide](https://developers.openai.com/codex/plugins/build) and [Claude Code marketplace guide](https://code.claude.com/docs/en/plugin-marketplaces) for client-specific options.

## License

The plugin code is licensed under [MIT](../../LICENSE). The [Synod icon](assets/icon.png) is © 2026 Locker Room Tools contributors. All rights reserved. See the [artwork notice](../../ASSETS.md).
