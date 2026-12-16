## MODIFIED Requirements

### Requirement: Explicit self-update

The explicit `synod update` command SHALL check for newer stable releases independently of background preferences, recent checks and installed plugins. Every update SHALL verify the same release assets as the bootstrap installer, reject a downgrade and preserve the previous executable on failure. Only an enabled managed startup check MAY initiate an update without this command.

#### Scenario: Successful upgrade

- **WHEN** the user runs `synod update` on a managed installation with an available newer release
- **THEN** the next invocation at the same path uses the new binary and the previous version is retained for cleanup

#### Scenario: No upgrade available

- **WHEN** the latest release is the same version or older
- **THEN** the active executable is unchanged

#### Scenario: Interrupted update

- **WHEN** the download, verification or activation fails
- **THEN** the command reports the failure and the installed version remains usable

#### Scenario: Standalone manual check

- **GIVEN** no plugins are installed and a background attempt occurred recently
- **WHEN** the user explicitly runs `synod update`
- **THEN** it checks immediately without consulting a marketplace or waiting for the configured interval

## ADDED Requirements

### Requirement: Optional background self-update

A managed stable MCP server with explicit user opt-in SHALL attempt a bounded asynchronous update check after successful startup when the installation-wide interval has elapsed. A check SHALL NOT delay MCP readiness, change the running session or write to protocol stdout. Development builds, unmanaged copies, custom configuration launches and users without opt-in SHALL skip background checks. Catalog lookups and reloads SHALL NOT schedule checks.

#### Scenario: Concurrent startup

- **GIVEN** several clients start the same installation with updates enabled and a check due
- **WHEN** those processes attempt the check
- **THEN** only one claims the interval and checks GitHub Releases
- **AND** other processes serve roles without waiting for the worker

#### Scenario: Successful activation

- **WHEN** a verified newer build becomes active in the background
- **THEN** current sessions keep their original binary and catalog and the next launch uses the new build
- **AND** existing rollback and offline cleanup rules still apply

#### Scenario: Offline, interrupted or locked

- **WHEN** a check times out, verification fails, the worker stops or Windows blocks replacement
- **THEN** the current executable and catalog remain usable and shutdown does not wait indefinitely
- **AND** automatic retries are bounded, a later eligible startup can retry and an explicit update remains available

#### Scenario: No opt-in

- **WHEN** an existing user starts a compatible server without enabling updates
- **THEN** startup and offline backup cleanup make no network request
