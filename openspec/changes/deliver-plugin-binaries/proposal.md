## Why

Codex, Claude Code and direct MCP clients can share one managed Synod executable. A skill fix should reach plugin users without a Go release. A binary fix should reach standalone users without installing or refreshing a marketplace.

## What Changes

- Bootstrap one verified per-user installation from either plugin using POSIX shell and PowerShell. Keep the existing standalone installers, explicit update command and backup collector.
- Allow users to enable a bounded background check at MCP startup. Preserve offline startup and avoid duplicate checks across clients.
- Version the shared integration independently of the executable. Have CI prepare and check both manifests together and declare the oldest compatible published Synod release.
- Keep the skill, MCP definitions and marketplace catalogs in this repository. Add concise MCP initialization guidance and test native client launch on GitHub Actions.

## Capabilities

### New Capabilities

- `plugin-delivery` — Bootstrap and run a shared installation from Codex and Claude Code.

### Modified Capabilities

- `installation` — Allow opt-in background updates alongside explicit updates. This delta builds on the [installation contract](../../specs/installation/spec.md).
- `release-pipeline` — Prepare independent plugin versions and check compatibility and native launch.
- `role-catalog` — Validate optional update preferences and supply short server instructions.

## Impact

The managed executable remains at the documented user path. Existing installations make no new network requests without opt-in. The client's plugin manager owns its installed package. The Synod updater owns the executable. No extra repository, per-client binary cache, platform branch, daemon or update service is required.
