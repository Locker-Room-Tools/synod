# Use Synod with coding agents

[Install Synod](installation.md) and edit the file printed by `synod config path`. Register the executable with a client that supports stdio MCP. Use an absolute path because the client's working directory can change.

## Choose a connection

For a bundled skill and MCP server, [install the local plugin](../plugins/synod/README.md). It works with both clients and leaves personal instruction files alone. Skip the direct registration below when using the plugin.

## Connect a client directly

These commands use the default macOS or Linux installation. In PowerShell, set `$bin = Join-Path $HOME '.local\bin\synod.exe'` instead. Choose the commands for your client.

```sh
bin="$HOME/.local/bin/synod"
```

| Client | Register | Inspect |
| --- | --- | --- |
| [Codex](https://developers.openai.com/codex/mcp/) | `codex mcp add synod -- "$bin"` | `codex mcp get synod` |
| [Claude Code](https://code.claude.com/docs/en/mcp) | `claude mcp add --scope user --transport stdio synod -- "$bin"` | `claude mcp get synod` |

For a different catalog, append `--config /absolute/path/to/team.toml` after the executable. For a large catalog with repeated choices, try [`--compact`](../README.md#compact-responses). Start a new session after changing the command.

## Give the lead a standing instruction

Choose one scope. Append the block below to an existing instruction file, preserving its other rules. Avoid repeating it at both scopes. Synod does not edit these files.

| Client | Personal defaults | Shared project rules |
| --- | --- | --- |
| [Codex](https://developers.openai.com/codex/guides/agents-md/) | `~/.codex/AGENTS.md` | `AGENTS.md` |
| [Claude Code](https://code.claude.com/docs/en/memory) | `~/.claude/CLAUDE.md` | `CLAUDE.md` |

```markdown
## Model preferences

Before delegating, read Synod's synod_roles with {} once per session.
Treat the catalog as preferences. Follow user instructions, project limits
and client permissions. Match independent work to a role by name and description.
Use the first available allowed model and its specified effort. Preserve fallback
order. If the user requires an unavailable model, report the conflict.
When a list is empty, keep the work local if permitted. Never invent a fallback.
Check delegated results before integrating them.
```

## Verify the setup

Ask the lead to show the ordered choices for review without launching a worker. With the unmodified example, the first eligible choice is `primary/reasoner` at `xhigh`. If that pair is unavailable, the next is `local/reviewer` with no effort specified. Actual model access and delegation capabilities depend on the client.

- **Missing tool** — Check the executable and configuration paths above, then reconnect. A valid Synod process waits for input on stdin.
- **Stale choices** — Run `synod reload` with the same configuration path and ask the lead to read the catalog again.
- **No delegation** — Confirm the client permits subagents and offers the selected model. A successful catalog read grants no additional permissions.

To disconnect, remove the instruction block and run `codex mcp remove synod` or `claude mcp remove --scope user synod`. Your preferences stay in the TOML file.
