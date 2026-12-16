# Synod

Synod is a local MCP server for sharing model preferences across coding agents. Define your own roles in TOML and rank models by provider and reasoning effort. Your lead agent reads the catalog in one call and decides what to delegate.

[Configuration example](#example) · [Installation](docs/installation.md) · [Roadmap](ROADMAP.md) · [Security](SECURITY.md) · [MIT](LICENSE)

## Installation

Install the [latest stable release](https://github.com/Locker-Room-Tools/synod/releases/latest) on macOS, Linux or Windows (arm64 and amd64). Follow the [installation guide](docs/installation.md) to verify the binary, configure roles and connect Codex. The installers run without administrator privileges or a Go toolchain.

### Build from source

Build with Go 1.25 or newer. From the repository root, run the following in a POSIX shell.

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

Ask the lead to call `synod_roles` with `{}` and check the returned roles. If startup fails, run the configured command directly. A valid server waits for MCP input. A configuration error goes to stderr and stops startup. See the [suggested standing instruction](ROADMAP.md#suggested-standing-instruction) for regular use.

## Commands

| Command | Result |
| --- | --- |
| `synod` | Start the MCP server over stdio. |
| `synod config path` | Print the selected configuration path. |
| `synod reload` | Validate edits and signal running servers. |
| `synod version` | Show the build version. |
| `synod update` | Check GitHub Releases and update a managed installation. |
| `synod cleanup` | Remove all verified inactive backups, including the rollback copy. |

When a managed release starts its MCP server, it keeps the newest verified backup below the running version and tries to remove older copies in the background. Only `synod update` checks GitHub for updates.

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

## Design decisions

- [Why the lead controls execution](docs/adr/0001-lead-controls-execution.md)
- [Why users define the roles](docs/adr/0002-user-defined-roles.md)
