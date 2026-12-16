## 1. Establish the installation baseline

- [x] 1.1 Complete the remaining Linux and Windows cycle in `manage-installations` and archive that change before applying the installation delta here.
- [x] 1.2 Test the existing managed path, backup lock and active executable checks. Define ownership detection and a documented safe path for ambiguous legacy installations.

## 2. Bootstrap the shared executable

- [x] 2.1 Package POSIX shell and PowerShell launchers. Write and verify installation receipts during bootstrap and updates, including safe failure and legacy migration tests. Reuse verified installer behavior and test all six target mappings, unsupported targets, interrupted transfers, concurrent first use and unsafe destinations.
- [x] 2.2 Resolve the absolute managed path, compare numeric versions against one minimum, preserve newer installs and report explicit upgrade steps for incompatible versions.
- [x] 2.3 Install both packages from a local Git fixture. Verify compatible offline startup, missing configuration, direct MCP reuse and removal without changing the shared executable or user data.

Local Git fixture on macOS with Codex 0.177.4 and Claude Code 2.1.337, plugin 0.1.0 and Synod v0.0.2. Both clients installed the package. Codex discovered the tool and skill. The command from Claude Code's installed manifest and the direct server returned the same six roles offline. Removing Claude's plugin left Codex working. Removing both preserved the binary, receipt and catalog byte for byte. The launcher test covers missing configuration. Workspace trust blocked Claude Code's native launch in this initial check. See 4.2 for follow-up results.

## 3. Add optional background updates

- [x] 3.1 Validate update options and test defaults, invalid intervals, reloads, custom paths and unchanged role data. Add initialization guidance and align the shared skill in both response modes.
- [x] 3.2 Implement one nonblocking due check per installation using persistent attempt state, bounded I/O and coordination with the existing updater and offline GC. Test simultaneous processes, stale state, cancellation and repeated starts with a controlled clock.
- [x] 3.3 Test opt-out, manual override without plugins, corrupt releases, downgrade attempts, Windows locks, recovery and rollback retention. Verify current sessions stay connected and the next launch sees the activated build.

[Installation and update checks](https://github.com/Locker-Room-Tools/synod/actions/runs/49852389152) cover simultaneous first use, legacy migration, interrupted downloads and unsafe destinations. The isolated build fixture exercises background activation with a live MCP session, the next launch, an explicit update and rollback retention. The native Windows test retries after releasing a file lock. A separate live check upgrades the published v0.0.1 binary to v0.0.2 and verifies offline MCP access.

## 4. Version and test the integration

- [x] 4.1 Add deterministic CI preparation of both manifest versions and a shared minimum. Test patch defaults, explicit versions, repeat generation, drift, reused versions and unpublished or incomplete minimum releases.
- [x] 4.2 Run isolated checks on Linux, macOS and native Windows. Exercise client discovery and installed MCP commands from paths with spaces, Unicode streams, stdin closure and a compact role lookup without Git Bash on Windows. Track trust-blocked tests separately.
- [x] 4.3 Exercise old plugin with new server, new plugin with minimum server, package-only upgrade, rollback and differing client refresh times. Verify binary-only changes need no plugin release. Preserve read-only PR permissions and manual binary publication.
- [x] 4.4 Document the stable marketplace source, independent version promotion and client refresh, first-run prerequisites, update consent, explicit update, duplicate registration migration and uninstall. Run strict OpenSpec validation, Go tests, installer fixtures, release checks and workflow linting.

The [plugin version workflow check](https://github.com/Locker-Room-Tools/synod/actions/runs/49854106841) validated the published v0.0.2 minimum and generated a 0.1.2 patch from 0.1.1. The downloaded patch applied cleanly in an isolated checkout and matched local generation. It changed only the two manifests. No version was published.

The [client checks](https://github.com/Locker-Room-Tools/synod/actions/runs/49875888851) exercised both installed commands on Linux, macOS and Windows. Each used a local release fixture for first use and restarted offline. Codex 0.177.4 discovered the skill and returned a Unicode role through MCP. Claude Code 2.1.337 discovered the server, but workspace trust blocked native launch. A role lookup inside Claude Code remains unverified.

The [compatibility checks](https://github.com/Locker-Room-Tools/synod/actions/runs/49875866230) exercised the previous package, the v0.0.2 server minimum, staggered client refresh and rollback. The shared installation and catalog survived package changes. `docs/plugins.md` covers setup, migration, updates and removal.
