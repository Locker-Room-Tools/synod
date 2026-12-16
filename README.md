<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/brand/synod-lockup-dark.svg">
    <img src="assets/brand/synod-lockup.svg" width="288" alt="Synod">
  </picture>
</h1>

<p align="center">
  One list of model preferences for your coding agents.
</p>

<p align="center">
  <a href="https://github.com/Locker-Room-Tools/synod/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/Locker-Room-Tools/synod?color=16796d"></a>
  <a href="https://github.com/Locker-Room-Tools/synod/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/Locker-Room-Tools/synod/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="MIT license" src="https://img.shields.io/badge/license-MIT-4266a6"></a>
</p>

Synod is a local MCP server. Define roles such as implementation and review in TOML, then rank the models and reasoning efforts you prefer for each. Codex and Claude Code can read the same catalog in one call. Your lead agent decides when to delegate and which available model to launch.

[Quick start](#quick-start) · [Example](#example) · [Agent instructions](docs/agents.md) · [Commands](#commands) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

## Quick start

Download **Source code (zip)** from the [latest release](https://github.com/Locker-Room-Tools/synod/releases/latest) and extract it. The installers verify the binary checksum and leave existing configurations alone. Supported platforms include macOS, Linux and Windows on amd64 and arm64.

For macOS or Linux, open the extracted folder in a terminal and run the following. On Windows, use the [PowerShell instructions](docs/installation.md#windows-powershell-7).

```sh
sh scripts/install.sh
bin="$HOME/.local/bin/synod"
"$bin" version
config=$("$bin" config path)
mkdir -p "$(dirname "$config")"
cp -n synod.example.toml "$config"
```

### Set up your roles

Edit `~/.config/synod/synod.toml` yourself or ask your agent to follow the [setup guide](docs/setup.md). If the agent cannot read this checkout, attach the guide to your message.

> Follow the Synod setup guide in `docs/setup.md`. Ask me what I delegate and which models, reasoning efforts and fallbacks I prefer. Show me the proposed TOML or diff before saving. After I approve, save it and verify the roles without launching any agents.

Choose **one** connection method per client.

### Local plugins

The [Synod plugin](plugins/synod/README.md) includes the MCP connection and a skill for choosing roles and fallbacks. Keep the extracted directory and run the commands below from its root. Plugin 0.1.0 can install the shared executable on first use. Earlier plugin packages require `synod` on PATH. See the [migration notes](plugins/synod/README.md#existing-installation) for older installations.

| Client | Register the local marketplace | Install |
| --- | --- | --- |
| Codex | `codex plugin marketplace add "$PWD"` | `codex plugin add synod@synod-local` |
| Claude Code | `claude plugin marketplace add "$PWD"` | `claude plugin install synod@synod-local` |

### Direct MCP connection

Use the full executable path if you only need the tool or manage the binary yourself.

| Client | Command |
| --- | --- |
| Codex | `codex mcp add synod -- "$bin"` |
| Claude Code | `claude mcp add --scope user --transport stdio synod -- "$bin"` |

### Check the connection

Start a fresh session and try this prompt.

> Call Synod's `synod_roles` with `{}`. Which model and effort would you use for review? Show the fallback order without starting any agents.

With the [sample file](synod.example.toml), review starts with `primary/reasoner` at `xhigh`, followed by `local/reviewer`. The disabled provider is absent. See [agent instructions](docs/agents.md) to make the check part of regular work.

### Build from source

Use an up-to-date Go toolchain (minimum language version 1.25). From the repository root, run the following in a POSIX shell.

```sh
go build -o synod .
config="$(./synod config path)"
mkdir -p "$(dirname "$config")"
cp -n synod.example.toml "$config"
```

Edit `~/.config/synod/synod.toml` to match your subscriptions. The example uses placeholder model names. The copy command preserves an existing file.

### Connect a source build to Codex

Register the executable with the Codex CLI, then start a new session in Codex Desktop.

```sh
codex mcp add synod -- "$PWD/synod"
```

For a separate configuration, use `codex mcp add synod -- "$PWD/synod" --config /absolute/path/to/synod.toml` instead. Synod reads only the selected file.

Ask the lead to call `synod_roles` with `{}` and check the returned roles. If startup fails, run the configured command directly. A valid server waits for MCP input. A configuration error goes to stderr and stops startup. See the [installation guide](docs/installation.md) for updates and backup cleanup.

## Commands

| Command | Result |
| --- | --- |
| `synod` | Start the MCP server over stdio. |
| `synod --compact` | Let the server choose a smaller [catalog response](#compact-responses) when possible. |
| `synod config path` | Print the selected configuration path. |
| `synod reload` | Validate edits and signal running servers. |
| `synod version` | Show the build version. |
| `synod update` | Check GitHub Releases and update a managed installation. |
| `synod cleanup` | Remove all verified inactive backups, including the rollback copy. |

When a managed release starts its MCP server, it keeps the newest verified backup below the running version and tries to remove older copies in the background. By default only `synod update` checks GitHub. See [optional background updates](docs/installation.md#optional-background-updates) for the opt-in settings in the next release.

### Find your configuration

Run `synod config path` to print the absolute path, even before the file exists. To check a client override, pass the same argument to the command, for example `synod config path --config ./team.toml`. Relative paths use the current working directory. Edit the file with your preferred editor.

## Refresh running servers

Synod caches the catalog in memory. After editing the default file, run `./synod reload`. For another file, use `./synod reload --config /absolute/path/to/synod.toml`. Ask the lead to call `synod_roles` again. Each connected server using that path refreshes on its next call without losing the connection.

The command validates the file before replacing a small `.synod-reload` marker beside it. Invalid edits leave the current catalog in place. If you edit the file again before the next call, repeat the reload. For a read-only directory, restart the MCP server through the client instead.

## Example

This sample `synod.toml` uses the same model at different reasoning efforts for writing and reviewing code. The provider and model names are illustrative.

```toml
[providers.secondary]
enabled = false

[roles.backend-review]
description = "Review backend changes for regressions and broken contracts."
preferences = [
    { model = "secondary/reviewer", effort = "high" },
    { model = "primary/reasoner", effort = "xhigh" },
    { model = "local/reviewer" },
]

[roles.implementation]
preferences = [
    { model = "primary/reasoner", effort = "medium" },
]
```

Role names are yours to choose. Each role has an optional description and a list of candidates in preference order. Each candidate specifies `provider/model` and, optionally, `effort`.

Disabling a provider removes it from every role without editing the lists. In this example, the first choice for backend review becomes `primary/reasoner` at `xhigh`, followed by `local/reviewer`.

## How the lead uses Synod

The server exposes a single read-only tool, `synod_roles`, through the Model Context Protocol (MCP). The lead agent reads the catalog once and uses it for both conversational requests and OpenSpec tasks.

The lead decides what to delegate, checks availability and runs agents with its own tools. It might keep a feature and its DTOs together, then ask a separate agent to review the change. Synod needs only the configuration file. The lead can consult it without sending Synod any source code, task prompts or provider credentials.

## Compact responses

The default server returns JSON objects. For a client that understands all three formats, add `--compact` to the server arguments and restart the connection. For example, register a source build with `codex mcp add synod -- "$PWD/synod" --compact`. The client still calls `synod_roles` with `{}`.

Synod chooses a format when it loads the filtered catalog. Small catalogs can keep the default format and still cost a few extra tokens for the decoding instructions. A reload can change the format, so check each response independently.

- Without `role_fields`, read the usual role objects.
- With `role_fields`, read each role as a row. Inline preferences are rows described by `preference_fields`.
- With `choices`, follow each role's `choice_indices` in order. Indices are zero-based and refer only to the current response's `choices` table. Read those rows using `preference_fields`.

For example, these roles use the same two choices in opposite orders.

```json
{
  "role_fields": ["name", "choice_indices"],
  "preference_fields": ["model", "effort"],
  "choices": [["team/solver", "high"], ["local/b"]],
  "roles": [["build", [0, 1]], ["review", [1, 0]]]
}
```

In the inline format the `review` row would be `["review", [["local/b"], ["team/solver", "high"]]]`. A missing trailing effort or description stays absent. An empty preference list means there is no eligible candidate.

To restore the default format, remove `--compact` and restart the server. No TOML changes are needed.

## Project

[Roadmap](ROADMAP.md) · [Release guide](docs/releasing.md) · [MIT license](LICENSE)

- [Why the lead controls execution](docs/adr/0001-lead-controls-execution.md)
- [Why users define the roles](docs/adr/0002-user-defined-roles.md)
