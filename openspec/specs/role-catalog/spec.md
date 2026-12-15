# role-catalog Specification

## Purpose

Give a lead agent a portable list of user-defined roles and ordered model preferences without requiring access to providers or project files.

## Requirements

### Requirement: Configuration selection at startup

Synod SHALL load `~/.config/synod/synod.toml` under the current user's home directory unless `--config <path>` selects another file. A relative override SHALL resolve against the process working directory. Synod SHALL load only the selected file before serving MCP requests and serve the same catalog until restart.

#### Scenario: Default file across projects

- **GIVEN** both `~/.config/synod/synod.toml` and a project-local `synod.toml` exist
- **WHEN** Synod starts without arguments
- **THEN** the catalog contains only the preferences from the user's default file

#### Scenario: An edit takes effect after restart

- **GIVEN** Synod starts with `--config ./prefs.toml` while a different default file exists
- **WHEN** the user edits `prefs.toml` after startup
- **THEN** calls in the running process still return the original preferences from `prefs.toml`
- **AND** a new process started with the same argument returns the edited preferences

### Requirement: Startup failure

If the selected file cannot be located, read, parsed or validated, Synod SHALL exit with a nonzero status before starting MCP. It SHALL write an actionable diagnostic to standard error and leave standard output empty. Diagnostics SHALL identify the path and the error location when available without dumping configuration contents.

#### Scenario: Missing default file

- **WHEN** Synod starts without arguments and the default file does not exist
- **THEN** startup fails with a diagnostic identifying the default path
- **AND** Synod creates no file

#### Scenario: Missing override

- **GIVEN** the default file is valid
- **WHEN** the user supplies `--config` with a nonexistent path
- **THEN** startup fails with a diagnostic naming that path and Synod does not fall back to the default

#### Scenario: Unreadable or malformed file

- **WHEN** the supplied file is unreadable or has invalid TOML syntax
- **THEN** the process exits unsuccessfully with no protocol output
- **AND** standard error identifies the path and the read or parse failure

### Requirement: Complete configuration validation

Synod SHALL validate the whole TOML document before filtering candidates. It SHALL reject malformed TOML, unknown fields, missing required fields, incorrect types and invalid identifiers. Provider names SHALL be nonblank and contain no slash. The optional provider field `enabled` SHALL be a boolean. No invalid file may produce a partial catalog.

#### Scenario: An invalid candidate would otherwise be filtered out

- **GIVEN** a valid role and a second role named `review` whose second entry uses a disabled provider and a numeric effort
- **WHEN** Synod validates the file
- **THEN** it rejects the entire file and identifies `review`, entry 2 and `effort` in the diagnostic

#### Scenario: Invalid model identifier

- **WHEN** an entry omits `model` or supplies `solver`, `/solver` or `team/`
- **THEN** Synod rejects the file and identifies the role, entry and model field

#### Scenario: Invalid provider setting

- **WHEN** a provider table uses `enable = false` or `enabled = "false"`
- **THEN** Synod rejects the file and identifies the offending provider and field

### Requirement: User-defined roles

Synod SHALL accept user-defined TOML tables under `roles`. Each role SHALL have a nonblank name, an optional string `description` and a required `preferences` array. The catalog SHALL contain exactly the configured roles, with their names and supplied descriptions unchanged.

#### Scenario: Roles specific to a team

- **WHEN** a file defines only `roles.api-review` with a description and `roles.docs-review` without one
- **THEN** the catalog contains both roles and only `api-review` has a `description` field
- **AND** Synod adds no predefined roles

#### Scenario: No configured roles

- **WHEN** a valid TOML file defines no roles
- **THEN** the tool returns `{"roles":[]}`

#### Scenario: Empty preference list

- **WHEN** a role explicitly sets `preferences = []`
- **THEN** the role remains in the result with an empty array

### Requirement: Ordered model preferences

Each preference SHALL contain a string `model` with a nonblank provider and model identifier separated by the first slash. An optional `effort` SHALL be a nonblank string. Synod SHALL accept unfamiliar identifiers and preserve the order, spelling and effort of every retained entry without inferring defaults or merging entries.

#### Scenario: Different efforts for the same model

- **WHEN** a role lists `team/solver` with effort `deep` followed by `team/solver` with effort `fast`
- **THEN** both entries appear in that order with their respective efforts

#### Scenario: New provider with a namespaced model

- **WHEN** a preference contains only `model = "new-lab/family/model-v2"` and the file has no provider tables
- **THEN** the entry contains exactly that model string and no effort field

### Requirement: Provider exclusions

Synod SHALL exclude a candidate from every role when its provider has `enabled = false` under `providers`. The match SHALL use the exact, case-sensitive provider identifier. Providers default to enabled. Synod SHALL keep roles with no remaining candidates and return an empty array for their preferences.

#### Scenario: First choice disabled across roles

- **GIVEN** `providers.team.enabled` is false
- **WHEN** `review` lists `team/a`, `team-plus/a` and `local/b` and `testing` lists `team/b` and `local/b`
- **THEN** `review` retains `team-plus/a` followed by `local/b`
- **AND** `testing` retains only `local/b`

#### Scenario: All candidates disabled

- **WHEN** the only role lists a single candidate from a disabled provider
- **THEN** the role remains in the catalog with `"preferences": []` and no substitute

### Requirement: Read-only catalog tool

Synod SHALL expose exactly one read-only MCP tool named `synod_roles` over stdio. It SHALL accept an empty object and return the entire catalog as one JSON object with a `roles` array. Each role SHALL contain `name`, optional `description` and `preferences`. Only preference order conveys priority. Standard output SHALL contain only MCP messages.

#### Scenario: Discover and read the complete catalog

- **WHEN** an MCP client lists tools and calls `synod_roles` with `{}`
- **THEN** the client discovers only `synod_roles` and receives all roles in one result
- **AND** for a single role `review` with one preference `local/a` and no optional fields the JSON payload is `{"roles":[{"name":"review","preferences":[{"model":"local/a"}]}]}`

#### Scenario: Unexpected arguments

- **WHEN** a client passes a role selector, a file path or a task prompt as a tool argument
- **THEN** Synod rejects the call without reading a caller-selected file or returning a partial catalog
- **AND** the next valid call still succeeds

### Requirement: Local advisory boundary

Synod SHALL serve the catalog without accessing provider APIs, credentials, project source or task prompts. It SHALL NOT launch workers, probe model availability, write to the configuration file or persist usage history.

#### Scenario: Offline session

- **GIVEN** a read-only configuration, no provider credentials and no network access
- **WHEN** the lead requests the catalog twice
- **THEN** both calls succeed without invoking a provider or starting a worker
- **AND** the configuration remains unchanged and no history is written
