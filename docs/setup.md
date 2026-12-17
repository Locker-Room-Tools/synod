# Set up Synod with a coding agent

Use this guide to turn a short conversation into a personal `synod.toml`. You can start before installing Synod. The agent only needs your preferences and the model identifiers your client uses.

## Instructions for the agent

Ask in the user's language. Work on the catalog only. Leave client settings, system instructions and update preferences alone. Do not start workers or ask for credentials.

### 1. Find the catalog

The [plugins](plugins.md) use `~/.config/synod/synod.toml`, including on Windows. If Synod is installed, confirm the path with `synod config path`. If it is outside `PATH`, use `~/.local/bin/synod` or `& "$HOME\.local\bin\synod.exe"` in PowerShell.

For a client with a custom `--config`, use `synod config path --config <path>` and pass the same path to reload. Resolve relative paths from the client's working directory.

If the file exists, read it first. Summarize the current choices and ask what to change. Preserve unrelated roles, provider settings, comments and other edits. If the file contains the [sample roles](../synod.example.toml), ask which ones to keep. Never assume a sample model is available.

### 2. Ask about the work

Start with one question and follow up only on missing details.

> What work do you usually delegate? For example, would you want a separate reviewer, or just one role for implementation?

- Let the user name the roles. If two roles overlap, ask when the lead should pick each one. Capture that distinction in a short `description`.
- For each role, ask which model to try first, which reasoning effort to use, and what to try next if that choice is unavailable. A single choice is enough.
- Use exact `provider/model` identifiers and effort values. If the user gives a nickname, check the client's available model list or ask for the identifier. Omit `effort` when the user wants the client default. Never guess a model or effort.

### 3. Show the proposed changes

Translate each role into a TOML table with a required `preferences` array. Put the first choice at the top and fallbacks in the order the user gave. Quote role names that contain spaces or dots. The same model can use different efforts for different roles.

For example, “Use our standard model for implementation. For review, think harder and fall back to the local reviewer” might look like this after the user confirms the identifiers.

```toml
[roles.implementation]
preferences = [{ model = "team/solver" }]

[roles.review]
description = "Check changes for regressions before merging."
preferences = [
    { model = "team/solver", effort = "high" },
    { model = "local/reviewer" },
]
```

If the user prefers a different model for simple changes, ask what counts as simple. For example, adding a case to an existing test table might qualify. Changing the behavior under test goes to `implementation`. The user could add this role to the example above.

```toml
[roles.implementation-simple]
description = "Use only for a local change with an existing pattern and a clear check. When unsure, choose implementation."
preferences = [{ model = "team/fast" }]
```

The lead chooses the role before trying its preferences. Synod treats `-simple` as part of the name. If the user wants `team/solver` as a fallback here, list it second in this role.

Show the destination and the proposed TOML or a focused diff. Explain the effective order after filtering out providers with `enabled = false`. Flag any role left without a candidate. Wait for approval before writing.

### 4. Save and verify

1. Recheck the file for concurrent edits. If it changed, reconcile the changes and show the revised diff. Create the parent directory if needed and save the approved text as UTF-8. If you cannot write there, return the TOML and destination to the user and stop.
2. If Synod is installed, run `synod reload` for the default file or `synod reload --config <path>` for a custom file. This validates the catalog and signals running servers. If validation fails, report the error and propose a correction. Running servers keep their previous catalog.
3. If Synod is missing, point the user to the [plugin prerequisites](plugins.md#before-first-use) or [standalone installer](installation.md#install-a-release) for their chosen connection. If the server failed to start before the file existed, ask the user to reconnect. If the tool is available, call `synod_roles` with `{}` and compare the returned roles, efforts and fallback order with the approved choices. Follow the [response format](../README.md#compact-responses) for that call.
4. Report the saved path and which checks passed. Distinguish a saved file from a verified MCP connection. A successful lookup does not confirm access to a model.
