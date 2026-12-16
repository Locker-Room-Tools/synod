## ADDED Requirements

### Requirement: Installation from the Synod repository

Codex and Claude Code SHALL each install Synod from the existing repository as one plugin containing a delegation skill, one stdio MCP definition, release metadata and launch scripts. Installation SHALL require no platform choice, separate Synod installation, shell profile edit, lifecycle hook or manual MCP registration.

#### Scenario: Clean client profile

- **GIVEN** a supported client, its documented shell prerequisites and a valid user catalog
- **WHEN** the user installs the plugin and connects from an unrelated project without Synod on PATH
- **THEN** the client discovers the skill and one server that answers `synod_roles` using compact mode
- **AND** no project settings, personal instructions or catalog files are changed

#### Scenario: Missing configuration

- **WHEN** the pinned server starts without the selected catalog
- **THEN** the existing startup diagnostic identifies the missing file
- **AND** the launcher neither invents preferences nor repeats the download to repair a configuration error

### Requirement: Native target resolution

The launcher SHALL use POSIX shell on macOS and Linux and PowerShell on native Windows. It SHALL automatically map the host to the release asset `synod-{darwin,linux,windows}-{amd64,arm64}` with the `.exe` suffix only on Windows. Commands SHALL resolve within the installed package independently of the working directory.

#### Scenario: Native Windows launch

- **GIVEN** an amd64 Windows host with a plugin path containing spaces and no Git Bash on PATH
- **WHEN** the client starts its installed MCP command
- **THEN** PowerShell selects `synod-windows-amd64.exe` and passes the MCP streams without text conversion

#### Scenario: POSIX launch

- **WHEN** the launcher runs on Apple silicon or a Linux aarch64 host
- **THEN** it selects `synod-darwin-arm64` or `synod-linux-arm64` respectively

#### Scenario: Unknown system or architecture

- **WHEN** the platform cannot be mapped to a supported asset
- **THEN** the launcher exits nonzero before network access or execution with a diagnostic on stderr and empty stdout

### Requirement: Verified acquisition before MCP startup

The launcher SHALL use one exact stable release tag and one SHA-256 per supported asset from the installed plugin. It SHALL verify cached executables before use. On a miss it SHALL download only the matching executable over HTTPS from the pinned Synod release, verify it in private staging and publish it atomically. It SHALL reject unsafe paths and ambiguous or invalid pins. Only MCP traffic SHALL reach stdout.

#### Scenario: First start and offline reuse

- **WHEN** a client starts with an empty cache and a valid release
- **THEN** it downloads and verifies only its own target and starts that executable with `--compact`
- **AND** a later start with a verified cache succeeds with networking disabled, without querying the latest release

#### Scenario: Corruption or failed download

- **GIVEN** a missing or modified cached binary
- **WHEN** verification, download or activation fails, including a timeout or interrupted transfer
- **THEN** startup fails with an actionable diagnostic on stderr and no protocol output
- **AND** no unverified file or alternate version runs and previously verified versions remain intact

#### Scenario: Unsafe input

- **WHEN** a pin contains a malformed tag, missing or duplicate digest, or a cache destination traverses a symlink or reparse point
- **THEN** the launcher rejects it before executing a binary or writing through that path

#### Scenario: Concurrent launches

- **WHEN** two sessions populate the same cache entry simultaneously
- **THEN** each successful launch observes a complete verified executable
- **AND** neither executes partial data or removes the other session's working file

### Requirement: Independent update and cleanup policies

The installed plugin SHALL select the binary version at MCP process start. Its launcher SHALL never ask for the latest version, invoke `synod update`, replace a standalone installation or interrupt a running server. Plugin cleanup SHALL be offline, best-effort and limited to verified older entries owned by that client. It SHALL preserve the selected and previous usable versions and skip locked, active, unrelated or modified entries.

#### Scenario: Changed or unchanged pin

- **WHEN** the client adopts a plugin update that changes the binary pin
- **THEN** its next MCP process selects the newly pinned release while existing sessions continue unchanged
- **AND** a skill-only update retaining that pin reuses a verified cached copy offline

#### Scenario: Different client versions

- **GIVEN** Codex and Claude Code have different pins and the same user has a standalone installation
- **WHEN** either plugin upgrades, rolls back or cleans its cache
- **THEN** the other client's offline start, standalone executable, backups and TOML remain intact

#### Scenario: Standalone update without a plugin

- **GIVEN** a managed standalone installation and no installed plugins
- **WHEN** the user explicitly runs `synod update` and restarts a directly registered server
- **THEN** the existing verified standalone update flow works without a marketplace, plugin cache or agent client

#### Scenario: Busy cache

- **WHEN** a cleanup candidate is locked or its ownership is uncertain
- **THEN** the current launch proceeds and leaves that candidate untouched
