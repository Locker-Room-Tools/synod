# Install and maintain Synod from GitHub Releases

## Why

Users should be able to install the public release without a Go toolchain and upgrade it without losing their role preferences.

## What Changes

- Provide per-user installation scripts for macOS, Linux and Windows.
- Add explicit version, update and cleanup commands independent of MCP startup.
- Verify downloads before changing the active binary. Keep one verified rollback copy during offline background cleanup at MCP startup.

## Capabilities

### New Capabilities

- `installation` — Install, update and clean up managed Synod releases.

### Modified Capabilities

None.

## Impact

This work follows the role catalog. It depends on the [release asset format](../publish-github-releases/specs/release-pipeline/spec.md). Tests use local release fixtures until production artifacts are available. No update runs automatically during a session.
