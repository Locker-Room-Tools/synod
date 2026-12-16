## Context

The [current plugins](../../../plugins/synod/README.md) register one stdio server and share a skill. The [installers](../../../docs/installation.md) select a native release, verify it and refuse to replace an existing user command. Their destination and latest-release policy make them unsuitable as unmodified MCP launch commands.

## Goals / Non-Goals

Provide one installation experience per client on macOS, Linux and Windows, with automatic architecture selection. Preserve direct CLI and MCP use without a marketplace. Keep release publication, package distribution and server startup independently testable.

This change does not add provider discovery, write a user's TOML, change the missing-file behavior, register a second MCP server, patch personal instructions or add a new client. Guided catalog creation can be specified separately. The existing [startup and reload contract](../../specs/role-catalog/spec.md) still applies.

## Decisions

### One release source, two update policies

| Installation | Who selects the version | When it changes | Storage |
| --- | --- | --- | --- |
| Standalone CLI or direct MCP | Installer, then explicit `synod update` | On request, effective at the next process start | Existing managed user executable and backups |
| Codex or Claude Code plugin | Release pin shipped with the installed plugin | At the first MCP start after the client adopts a changed pin | Client-specific plugin data, keyed by version and target |

GitHub Releases is the distribution channel in both cases. Share the asset naming convention, checksums and test vectors. Reuse shell routines where they can be packaged without reaching outside the installed plugin. Keep plugin caches outside the standalone GC scope. An old plugin must never downgrade the user's CLI. A marketplace refresh is a client action, with no assumed refresh interval. A standalone user can update without either agent installed.

### Publish before referencing a release

Keep the existing catalogs and `plugins/synod` in this repository. Use a single package across architectures. Continue manual publication from the tested release branch. Build the pin from the verified release tag and its six SHA-256 entries. A tag file and the existing checksum format are sufficient for both shells without a JSON parser. Keep binary and plugin versions separate so skill-only releases reuse a pin.

Generate a candidate pin as a workflow artifact. After successful publication, ship the pin and bumped client manifests together through a reviewed change to the marketplace source. The previous pin stays usable while that review is pending. This avoids embedding the hash of a build inside its own source commit. Never edit an existing release or bypass branch protection. Test that the documented marketplace ref actually delivers the new package. If publication fails, keep serving the previous pin.

### Launch from the installed package

Use a POSIX `sh` entry point on macOS and Linux and PowerShell on Windows. First test an extensionless POSIX launcher beside a `.cmd` shim that invokes the packaged `.ps1`. Treat extension resolution as a hypothesis. Exercise both clients on native Windows before settling on an entry point. If one host cannot resolve it, use a supported host-specific entry point and repeat the same test. Preserve the single user-facing plugin and automatic target selection.

Resolve scripts and metadata from the installed plugin root and pass the client's persistent plugin data directory explicitly. Keep the two client manifests small. Never assume that the repository checkout, the workspace, a global Synod executable, Node.js or Go is available. Prefer built-in Windows PowerShell compatibility and test the actual supported version. Preserve raw MCP streams, including UTF-8 data, without PowerShell pipeline conversion. Allow for a bounded cold download in client startup timeouts.

Read only the bundled, validated tag and asset hash. Construct the URL from a fixed HTTPS repository prefix and known target names. Match exactly one checksum, never source metadata as shell code, and verify cached bytes before execution. Use private staging in the same cache directory, reject links and Windows reparse points, verify before atomic publication, and recheck a concurrent winner. Send diagnostics to stderr. On failure, leave prior versions intact and report how to retry or revert the plugin. Never substitute a different build silently.

### Cache and instructions

Separate client roots let two different pins coexist. Reclaim only identifiable, verified superseded entries in the launcher's own cache. Keep the current and previous usable version, skip busy or uncertain entries and retry later. Do not mix this with the standalone backup collector.

Keep the trigger short in MCP `instructions` and the decoding procedure in the existing skill. Both explain that a catalog lookup grants no authority to delegate. No lifecycle hook is required for delivery. If configuration is missing, point users to the existing setup steps, with no invented model preferences.

## Risks / Trade-offs

- A new pin needs a network connection once. Report an unavailable release explicitly and document offline preparation.
- The package is a trust boundary. A pinned digest checks downloaded bytes against the installed package. It does not authenticate a compromised package.
- A successful script run does not prove the host can resolve it. Test client discovery, native process launch, timeouts, stdin closure and a real MCP exchange separately. Record any client trust or login gate as unverified.
- A hosted runner tests its actual CPU. Use fixtures to cover the other architecture and label those results accurately.

## Migration Plan

First prove launch resolution using fixtures. Then add verified acquisition, cache retention, server guidance and release metadata. Bootstrap the first pin from an already published compatible release. For existing manual registrations, document how to avoid duplicates without editing client settings automatically. Roll back by publishing a corrected plugin version that references a previously verified compatible pin. The standalone command and user catalog remain untouched.
