## Context

The [plugins](../../../plugins/synod/README.md) currently rely on PATH. The [standalone installers](../../../docs/installation.md) already download and verify GitHub Releases. The managed updater preserves the previous executable and the offline collector retains one rollback copy. Reuse these mechanisms for all agents.

## Goals / Non-Goals

Provide one binary per user, support updates without a plugin and let the two clients adopt integration releases at different times. Preserve direct MCP use, catalog validation, explicit reloads and the lead's authority over delegation. This change does not add a package registry, patch user instructions, create role preferences or install another client.

## Decisions

### Two version numbers serve different purposes

| Example | Owner | Meaning |
| --- | --- | --- |
| Plugin `0.1.1` | Integration release workflow | Same package version in both manifests. Changes when the delivered integration changes. |
| Minimum Synod `v0.0.2` | Integration maintainers | Oldest published server compatible with this package. This is a lower bound. |
| Installed Synod `v0.0.4` | Managed updater | Actual shared executable. A newer compatible build stays installed. |

These numbers are illustrative. Store the minimum once in the package in a form both shells can read. Compare numeric version components. Changes to the skill, launchers, MCP definitions, assets or compatibility floor require a plugin version bump. A binary-only release can leave both plugin manifests unchanged. Preserve the MCP and CLI behavior required by supported older plugins when releasing a new binary. A breaking server change needs a separate migration plan before promotion.

### CI prepares the version and clients adopt it

Keep the catalogs and `plugins/synod` in the Synod repository. Use a single protected marketplace source on `main` for stable installs. Document explicit source selection so the development branch never serves as the stable feed.

1. Prepare an integration change on a feature branch. A version preparation job computes the next patch from the last released plugin by default or accepts an explicit higher stable version. It renders both manifests and emits a reviewable patch. Repeating the job for the same inputs produces the same files.
2. Apply the patch to the integration PR. Read-only CI compares the proposed package with its base, rejects version drift and validates the minimum against published stable releases for all six targets. Check launch and compatibility with local fixtures. Never grant release credentials to PR jobs.
3. Promote through reviewed branches to `main`. A plugin-only promotion requires no Go tag, binary publication or update to the standalone command. When a plugin needs a new binary, publish that binary through the existing manual release first. Promote the higher minimum in a follow-up change.
4. The client fetches the new package on its own refresh schedule or explicit user refresh. Test the documented refresh and reconnect steps for each client. CI cannot update a local plugin cache. Roll back a faulty package by publishing the known-good contents with a higher plugin version. Never downgrade a shared binary to match an older plugin.

### One shared executable

Resolve the documented absolute user path, including `.exe` on Windows. Do not select a workspace binary or an unrelated PATH entry. A missing installation triggers the packaged equivalent of the existing verified installer. Reuse installer logic through packaging and test against the same fixtures. Stage in the destination filesystem, reject links and reparse points, verify the matching SHA-256 entry and never overwrite a concurrent winner. Reopen and verify the winning installation. Treat unknown or unmanaged existing destinations as collisions before executing them. Before executing an existing file, require a matching SHA-256 receipt from a verified install or update. Keep the receipt next to the executable under the same maintenance lock. A path, executable name or self-reported version alone cannot establish ownership. Treat missing, stale or invalid receipts as unknown. Do not execute an unknown file to probe its version. For legacy installs, document moving the old file aside and reinstalling a verified release while preserving the catalog. Direct registrations remain available during migration. The receipt protects against accidental collisions and cannot authenticate a compromised user account.

Use a POSIX shell entry point and a PowerShell entry point. Test an extensionless POSIX script beside a Windows command shim invoking the packaged PowerShell script. Verify actual resolution in both clients before committing to this layout. Keep paths relative to the installed package, use an absolute managed executable path, and preserve raw stdio including UTF-8 and shutdown. Avoid extra runtime dependencies.

Launch a compatible server immediately with `--compact`. If an existing installation is too old, report the exact minimum and explicit update command. Never bypass a user's disabled background updates or assume a running session can switch builds. Initial installation from an absent path is distinct from changing an existing executable.

### Optional shared update check

The user can enable background checks in the default user catalog.

```toml
[updates]
enabled = true
interval = "24h"
```

Omitted settings preserve explicit-only updates. The interval defaults to 24 hours and accepts positive Go durations. Validate settings with the rest of the catalog, exclude them from MCP responses and never change the TOML on disk. A process using a custom `--config` cannot authorize an installation-wide update. Settings changes affect check scheduling at the next start. Older binaries reject unknown keys, so document upgrading the executable before adding this section.

After valid startup, a managed stable process may make one asynchronous attempt. Use the existing maintenance lock for a short atomic claim and persist the last attempt per installation outside the catalog. Check eligibility under lock, suppress simultaneous claims and bound retries after failures. Release the lock before network I/O. Bound the worker lifetime, handle interrupted claims and recheck the active executable under the existing activation lock before replacing it. Ensure offline cleanup cannot starve the update check. Manual `synod update` bypasses the interval and continues to use the same verified release and rollback path.

A running process keeps serving its original version. A successful update is visible to the next process. If Windows blocks replacement, keep the current executable usable and provide retry guidance. No loop, external scheduler or network request per role lookup is required.

## Risks / Trade-offs

- A client with a stale plugin may encounter a newer server. Exercise the previous plugin with the candidate binary and the new plugin with its declared minimum.
- Concurrent starts, slow networks and locked files must not block an already usable installation. Keep update output off MCP stdout.
- A hosted runner tests its actual CPU. Distinguish target mapping fixtures, direct script runs and actual client launches. A trust or login prompt leaves that client check unverified.

## Migration Plan

The [native upgrade run](https://github.com/Locker-Room-Tools/synod/actions/runs/49826967904) establishes the installation baseline. Preserve explicit-only behavior by default. Verify an existing managed installation and a clean bootstrap before promoting the first plugin. Document duplicate registration removal, update opt-in, independent client refresh and how to uninstall either plugin while retaining the shared command and user catalog.
