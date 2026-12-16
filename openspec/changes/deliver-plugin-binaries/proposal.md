## Why

Today both plugins run `synod` from PATH. A user must install it separately and keep the client environment, binary and skill compatible. We already publish verified binaries for all six targets. An agent should be able to start the matching release directly from a plugin installation.

## What Changes

- Keep both marketplace entries, the shared delegation skill and launchers in this repository. Select the host target automatically with POSIX shell or PowerShell.
- Fetch one exact GitHub Release asset before the first MCP start, verify it against the plugin's digest and reuse it offline. Isolate cached versions from the standalone installation and from other clients.
- Generate the plugin's release metadata from verified assets. Exercise the installed launch commands on GitHub Actions, including native Windows.
- Explain when to consult Synod through MCP initialization and the shared skill. Preserve user instructions, role configuration and control of delegation.

## Capabilities

### New Capabilities

- `plugin-delivery` — Acquire, verify, run and retire native binaries for Codex and Claude Code.

### Modified Capabilities

- `release-pipeline` — Check installed launchers and prepare a verified release pin for a subsequent plugin update.
- `role-catalog` — Supply short server instructions during initialization.

## Impact

A cold plugin launch needs GitHub access. A verified cache hit and the MCP server itself stay offline. Direct MCP users keep the [standalone maintenance flow](../manage-installations/specs/installation/spec.md) with explicit `synod update`. No additional repository, release service, platform branch, background update scheduler or client-specific Go server is needed. This change specifies behavior only.
