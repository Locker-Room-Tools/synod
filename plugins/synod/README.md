# Synod for Codex and Claude Code

This directory contains a local plugin for each client. Both use the same [delegation skill](skills/delegate/SKILL.md) and [stdio MCP server](.mcp.json). They run `synod --compact` with the default catalog. The skill guides a lead when choosing models. It grants no permissions and starts no workers by itself.

## Install from a local checkout

1. [Install Synod](../../docs/installation.md) version 0.0.2 or newer and configure roles. Skip direct MCP registration. If already registered, remove the direct entry first to avoid duplicate tools.
2. Make sure the client can execute the intended binary by name. In a POSIX shell you can run `export PATH="$HOME/.local/bin:$PATH"` before launching the client. On Windows include `$HOME\.local\bin` on your user PATH. Verify `synod version`. For clients with a separate environment, use the [absolute-path setup](../../docs/agents.md) if needed.
3. Keep the trusted source checkout or extracted release directory. Run the following from its **root**, where the two marketplace files live. Choose the section for your client.

### Codex

```sh
codex plugin marketplace add "$PWD"
codex plugin add synod@synod-local
codex mcp list
```

Look for the enabled Synod server. In a fresh session ask Codex to use the Synod delegate skill to show the review choices without launching an agent.

### Claude Code

```sh
claude plugin marketplace add "$PWD"
claude plugin install synod@synod-local
claude plugin details synod@synod-local
```

After restarting Claude Code, check `/mcp` and try `/synod:delegate Show review choices without starting a worker`. The plugin includes one skill and one MCP server.

## Maintenance

Run `synod reload` after changing the TOML file and ask the lead to refresh its catalog. The binary and the local plugin are separate. After `synod update`, reconnect the client. To replace the plugin source, remove the plugin and marketplace, then repeat setup from the new directory.

| Client | Remove plugin | Remove marketplace |
| --- | --- | --- |
| Codex | `codex plugin remove synod@synod-local` | `codex plugin marketplace remove synod-local` |
| Claude Code | `claude plugin uninstall synod@synod-local` | `claude plugin marketplace remove synod-local` |

See the [Codex plugin guide](https://developers.openai.com/codex/plugins/build) and [Claude Code marketplace guide](https://code.claude.com/docs/en/plugin-marketplaces) for client-specific options.
