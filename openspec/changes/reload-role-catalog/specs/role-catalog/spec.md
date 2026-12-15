# Explicit catalog refresh

## MODIFIED Requirements

### Requirement: Configuration selection at startup

Synod SHALL load `~/.config/synod/synod.toml` under the current user's home directory unless `--config <path>` selects another file. A relative override SHALL resolve against the process working directory. Synod SHALL load only the selected file before serving MCP requests and cache the result until an explicit reload or process restart.

#### Scenario: Default file across projects

- **GIVEN** both `~/.config/synod/synod.toml` and a project-local `synod.toml` exist
- **WHEN** Synod starts without arguments
- **THEN** the catalog contains only the preferences from the user's default file

#### Scenario: An edit takes effect after restart

- **GIVEN** Synod starts with `--config ./prefs.toml` while a different default file exists
- **WHEN** the user edits `prefs.toml` after startup without requesting a reload
- **THEN** calls in the running process still return the original preferences from `prefs.toml`
- **AND** a new process started with the same argument returns the edited preferences

## ADDED Requirements

### Requirement: Explicit reload command

The command `synod reload` SHALL use the server's default and override rules and validate the entire selected file before signaling a refresh. It SHALL NOT change the TOML file or start an MCP session. If validation or signaling fails it SHALL return a nonzero exit code with a diagnostic on stderr and leave any earlier signal intact.

#### Scenario: Invalid edit
- **GIVEN** running servers with valid cached roles
- **WHEN** a user edits the file to contain an invalid candidate and runs `synod reload`
- **THEN** the command fails and the servers continue to return their prior catalogs

#### Scenario: Unrelated file at the signal path
- **WHEN** an unrelated file or symbolic link occupies the signal path
- **THEN** normal catalog reads still succeed and the reload command refuses to overwrite the entry

#### Scenario: Explicit path
- **WHEN** the user runs `synod reload --config ./other.toml` with valid input in a writable directory
- **THEN** the command succeeds and only signals processes using that configuration path

### Requirement: Consistent refresh on the next call

Running servers SHALL apply a successful reload on the next `synod_roles` call without disconnecting clients. They SHALL return only complete catalogs. An intervening edit that differs from the signaled bytes SHALL cause a tool error without replacing the cache. A subsequent valid reload SHALL restore service through the same connections.

#### Scenario: Multiple clients and separate configurations
- **GIVEN** two processes using one file and a third using a different file
- **WHEN** the user changes and reloads the shared configuration
- **THEN** both connected clients receive the updated roles on their next calls
- **AND** the third receives its existing catalog

#### Scenario: Edit after validation
- **WHEN** the file changes between a successful reload and the next call
- **THEN** the call fails without returning an unapproved or stale catalog
- **AND** reloading the valid current file makes the next call succeed

#### Scenario: Repeated content
- **GIVEN** a server started with content B while a marker for content A already existed
- **WHEN** the user restores A and runs reload again
- **THEN** the connected client receives A on the next call
