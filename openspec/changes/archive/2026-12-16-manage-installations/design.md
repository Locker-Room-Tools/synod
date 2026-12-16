# Per-user release management

## Context

The server runs through an MCP client's stdio connection. Its normal startup must remain offline. Publishing the first public release is separate work.

## Goals / Non-Goals

Provide a stable executable path across updates and preserve the user's configuration. Avoid elevated permissions, package managers, background network checks and shell profile changes.

## Decisions

- Target darwin, linux and windows on amd64 and arm64. Use a POSIX shell script and a PowerShell script for bootstrap. Use the same release names for updates.
- Download from the public GitHub Releases endpoint for `Locker-Room-Tools/synod`. The asset name is `synod-<os>-<arch>` with `.exe` on Windows. Verify an exact filename match against `checksums.txt`. Do not run downloaded scripts as part of the update.
- Use explicit `synod update` and `synod cleanup` commands. Stage the new binary on the same filesystem and preserve the current version until successful activation. Limit cleanup to managed inactive binaries. Install at `~/.local/bin/synod` (`synod.exe` on Windows). Cleanup checks a separate ownership marker and a matching digest for each inactive file under `.synod-backups/`.
- Start one local cleanup pass after the initial catalog loads in a managed stable release. Reuse the maintenance lock. Keep the highest verified version below the running version so a restart after an update preserves a rollback copy. Wait for the worker on normal shutdown to release the lock. Leave failed attempts for the next launch.
- Validate the flow against synthetic releases, including unavailable assets, before enabling publication.

## Risks / Trade-offs

A running executable can be locked. If replacement is blocked, retain the previous installation and tell the user to close clients and retry. A checksum delivered by the same release detects corruption but cannot authenticate a compromised publisher.
