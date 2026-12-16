# installation Specification

## Purpose

Install, update and remove obsolete Synod binaries without disturbing the user's configuration or running sessions.

## Requirements

### Requirement: Verified user installation
Installation scripts SHALL select the native release asset for supported macOS, Linux and Windows hosts, verify its SHA-256 digest and install it without administrator privileges. They SHALL preserve existing TOML files and refuse unsupported targets. Bootstrap SHALL refuse existing unmanaged destinations, including symbolic links, without replacing them.

#### Scenario: First installation
- **WHEN** a supported user runs the installer with a valid release
- **THEN** the installed command reports the release version without needing a configuration file

#### Scenario: Existing unrelated executable or link
- **WHEN** a file or symbolic link already occupies the destination before a fresh installation
- **THEN** the installer fails without changing the existing entry or its target

#### Scenario: Corrupt or missing asset
- **WHEN** the binary is missing or has no unique matching checksum or its digest is incorrect
- **THEN** installation fails and leaves the active executable unchanged

### Requirement: Explicit self-update
Only an explicit update command SHALL check for newer stable releases. An update SHALL verify the same release assets as the bootstrap installer, reject a downgrade and preserve the previous executable on failure.

#### Scenario: Successful upgrade
- **WHEN** the user runs `synod update` on a managed installation with an available newer release
- **THEN** the next invocation at the same path uses the new binary and the previous version is retained for cleanup

#### Scenario: No upgrade available
- **WHEN** the latest release is the same version or older
- **THEN** the active executable is unchanged

#### Scenario: Interrupted update
- **WHEN** the download, verification or activation fails
- **THEN** the command reports the failure and the installed version remains usable

### Requirement: Scoped cleanup
The `synod cleanup` command SHALL remove only inactive versions created by Synod. It SHALL preserve the active binary, user files and unrelated entries, and SHALL NOT follow links into other directories.

#### Scenario: Mixed contents
- **WHEN** the installation contains a previous managed binary, the active binary, user data and a symbolic link
- **THEN** cleanup removes only the previous managed binary
- **AND** repeating cleanup makes no further changes

### Requirement: Offline background cleanup
A managed stable release SHALL attempt cleanup once in the background after loading its initial MCP catalog. It SHALL preserve the highest verified backup version below the running version and remove only older verified backups. Development builds and unmanaged executables SHALL skip automatic cleanup. Only explicit cleanup MAY remove the rollback copy.

#### Scenario: Preserve the last usable version
- **WHEN** a managed server at `v1.9.0` has verified backups of `v1.8.9` and `v1.8.10` and a modified backup of `v1.8.11`
- **THEN** it removes only `v1.8.9` and its marker
- **AND** it serves the catalog without making a network request

#### Scenario: Concurrent maintenance
- **WHEN** another process holds the installation lock at server startup
- **THEN** the server serves roles without modifying backups or waiting for the lock
- **AND** the next server launch attempts cleanup again
