# Use Synod with coding agents

Use the [setup guide](setup.md) to create a role catalog, then choose how to connect your client.

## Choose a connection

Use the [plugin guide](plugins.md) to install the bundled skill and MCP server for Codex or Claude Code. Choose one connection per client. The guide covers [switching from direct MCP](plugins.md#switch-an-existing-client).

## Connect a client directly

[Install Synod](installation.md) and follow any printed `PATH` instructions. If your client does not inherit your shell's `PATH`, replace the final `synod` with the quoted absolute executable path. For [Kimi Code](#kimi-code), use that path in JSON.

| Client | Register | Inspect |
| --- | --- | --- |
| [Codex](https://developers.openai.com/codex/mcp/) | `codex mcp add synod -- synod` | `codex mcp get synod` |
| [Claude Code](https://code.claude.com/docs/en/mcp) | `claude mcp add --scope user --transport stdio synod -- synod` | `claude mcp get synod` |
| [OpenCode 2.3](#opencode) | `opencode mcp add synod --global -- synod` | `opencode mcp list` |

For a different catalog, append `--config /absolute/path/to/team.toml` after the executable. For a large catalog with repeated choices, try [`--compact`](../README.md#compact-responses). Start a new session after changing the command.

### OpenCode

The command above registers Synod for your user account. Check your project and global [MCP settings](https://opencode.ai/docs/mcp-servers/) first. If either already starts Synod, keep one entry and skip registration. You can try the connection without editing any instruction files.

Open a fresh session in another directory and run `opencode mcp list`. On OpenCode 2.3.0 the first result can be empty or show `pending`. Check again against the same running service before changing the configuration. Once `synod` shows `connected`, ask the lead to verify the tool call.

> Call Synod's `synod_roles` with `{}` once. Show the review candidates in order, preserving omitted effort. Flag settings you cannot apply. If the call fails, report the error. Do not start a worker.

With the [sample catalog](../synod.example.toml), compare the response with [the expected review choices](#verify-the-setup). A connection alone does not confirm a role lookup.

OpenCode 2.3.0 exposes Synod through Code Mode. The lead can run `return await tools.synod.synod_roles({})` inside `execute`. Inspecting preferences does not authorize delegation.

For an authorized delegation, OpenCode's `subagent` tool allows a model override only when the user explicitly requests a particular model or variant. A catalog entry alone does not grant that permission. When requested, use `provider/model` or `provider/model#variant` for a [supported variant](https://opencode.ai/docs/models/#variants). For example, use `#high` only if that model offers it. Leave the suffix off when effort is absent. Report an unavailable model or unsupported effort instead of guessing a substitute.

To disconnect, open the file printed by `mcp add` (normally `~/.config/opencode/opencode.json`). In OpenCode 2.3.0, delete only the `synod` entry under `mcp.servers`. Restart OpenCode and check that Synod is gone. Keep the executable and TOML.

### Kimi Code

Add this entry to `mcpServers` in [Kimi's MCP configuration](https://www.kimi.com/code/docs/en/kimi-code-cli/customization/mcp.html) at `~/.kimi-code/mcp.json`. Replace the example path with the absolute path to your binary. Preserve other entries and check the project configuration for duplicates first.

```json
{
  "mcpServers": {
    "synod": { "command": "/absolute/path/to/synod", "args": [] }
  }
}
```

Open a new session, check `/mcp` and try the [inspection prompt](#opencode). To disconnect, delete only the `synod` entry and restart the client.

## Optional standalone skill

After connecting MCP, install the [delegation skill](../plugins/synod/skills/delegate/SKILL.md) with Node.js and [skills](https://github.com/vercel-labs/skills). [OpenCode](https://opencode.ai/docs/skills/) and [Kimi Code](https://www.kimi.com/code/docs/en/kimi-code-cli/customization/skills) both discover `~/.agents/skills/delegate`. Install once. If that path already belongs to another skill, skip installation and use the standing instruction below.

```sh
npx skills@1.11.0 add https://github.com/Locker-Room-Tools/synod/tree/main/plugins/synod/skills/delegate --skill delegate -a opencode -g
```

For Kimi Code, replace `opencode` with `kimi-code-cli`. This installs instructions only. It leaves the executable, MCP registration and catalog alone.

In a fresh OpenCode session, ask the lead to load `delegate` and show the review choices without starting a worker. In Kimi Code, try `/skill:delegate Show the review choices without starting a worker.` If the client cannot apply a model or effort, ask it to report the limitation.

To remove the shared skill, run `npx skills@1.11.0 remove delegate -a opencode -g` with the same agent name used for installation. Removal affects every client reading that path.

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
