# Synod

Synod gives your coding agents a shared set of model preferences. Define which models you trust for implementation, review or any other role in one portable TOML file.

**Design stage** · [Roadmap](ROADMAP.md) · No runnable server yet.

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

The planned server exposes a single read-only tool, `synod_roles`, through the Model Context Protocol (MCP). The lead agent reads the catalog once and uses it for both conversational requests and OpenSpec tasks.

The lead decides what to delegate, checks availability and runs agents with its own tools. It might keep a feature and its DTOs together, then ask a separate agent to review the change. Synod needs only the configuration file. The lead can consult it without sending Synod any source code, task prompts or provider credentials.

## Design decisions

- [Why the lead controls execution](docs/adr/0001-lead-controls-execution.md)
- [Why users define the roles](docs/adr/0002-user-defined-roles.md)
