# Plugin delivery

## Purpose

Let Codex and Claude Code install and launch one verified Synod executable that also works for direct MCP clients. Allow each client to refresh its integration independently while preserving the shared installation and the user's catalog.

## ADDED Requirements

### Requirement: Native plugin bootstrap

Codex and Claude Code SHALL install their integrations from the Synod repository. Each package SHALL expose the shared delegation skill and one stdio MCP definition. POSIX shell and PowerShell launchers SHALL select the native release for macOS, Linux or Windows on amd64 or arm64 without manual platform selection, global PATH changes, lifecycle hooks or edits to user instructions.

#### Scenario: Clean installation

- **GIVEN** a valid catalog and no managed executable
- **WHEN** either client launches its installed plugin from an unrelated directory
- **THEN** the launcher installs one verified stable release at the documented per-user path and starts it with `--compact`
- **AND** a directly registered client can run the same executable without the plugin

#### Scenario: Concurrent first use

- **WHEN** both clients attempt installation at once
- **THEN** only a complete verified installation becomes active and a losing installer rechecks the winner before use
- **AND** no partial file is executed and the user catalog remains unchanged

#### Scenario: Unsafe or failed bootstrap

- **WHEN** the destination is unmanaged, linked or a reparse point, the target is unsupported, or download or verification fails
- **THEN** the launcher exits nonzero with actionable stderr, empty stdout and no replacement of existing files

#### Scenario: Native Windows launch

- **GIVEN** an installed plugin in a path containing spaces on Windows without Git Bash
- **WHEN** the client launches its installed command
- **THEN** PowerShell resolves the correct native executable and MCP streams preserve UTF-8 data and stdin closure

### Requirement: Shared binary compatibility

Each package SHALL declare a minimum stable Synod version. Launchers SHALL use the same compatible managed installation as standalone users. Launchers SHALL NOT check for the latest release on a compatible start, pin or downgrade an existing binary, or silently update an incompatible installation. Only MCP traffic SHALL reach stdout.

#### Scenario: Different package versions

- **GIVEN** two different client package versions and an installed Synod newer than both minimums
- **WHEN** each launcher starts offline
- **THEN** both launch the existing executable without downloading or installing another copy
- **AND** refreshing or removing one plugin leaves the other client, the managed executable, backups and TOML intact

#### Scenario: Minimum is unmet

- **WHEN** the installed version is below the package minimum
- **THEN** startup fails with the required version and an explicit `synod update` recovery step on stderr
- **AND** the launcher does not start an incompatible MCP server or change the installation

#### Scenario: Missing configuration

- **WHEN** a compatible server starts without its selected catalog
- **THEN** the existing missing-file diagnostic is preserved and the launcher neither invents preferences nor reinstalls the binary
