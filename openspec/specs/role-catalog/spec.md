# role-catalog Specification

## Purpose

Give a lead agent a portable list of user-defined roles and ordered model preferences without requiring access to providers or project files.

## Requirements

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

Synod SHALL expose exactly one read-only MCP tool, `synod_roles`, over stdio. It SHALL accept `{}` and return the complete catalog as a JSON object with a `roles` array. Roles SHALL remain objects with `name`, optional `description` and `preferences` unless the operator opts into compact mode at startup. Only preference order conveys priority. Standard output SHALL contain only MCP messages.

#### Scenario: Discover and read the complete catalog

- **WHEN** an MCP client lists tools and calls `synod_roles` with `{}` using the default server settings
- **THEN** the client discovers only `synod_roles` and receives all roles in one result
- **AND** for a single role `review` with one preference `local/a` and no optional fields the JSON payload is `{"roles":[{"name":"review","preferences":[{"model":"local/a"}]}]}`

#### Scenario: Unexpected arguments

- **WHEN** a client passes a role selector, a file path or a task prompt as a tool argument
- **THEN** Synod rejects the call without reading a caller-selected file or returning a partial catalog
- **AND** the next valid call still succeeds

#### Scenario: Existing client with many repeated preferences

- **GIVEN** the server starts without opting into compact responses
- **WHEN** many roles have identical preferences
- **THEN** the tool still returns ordinary v1 objects without headers, indices or duplicate structured content

### Requirement: Local advisory boundary

Synod SHALL serve the catalog without accessing provider APIs, credentials, project source or task prompts. It SHALL NOT launch workers, probe model availability, write to the configuration file or persist usage history.

#### Scenario: Offline session

- **GIVEN** a read-only configuration, no provider credentials and no network access
- **WHEN** the lead requests the catalog twice
- **THEN** both calls succeed without invoking a provider or starting a worker
- **AND** the configuration remains unchanged and no history is written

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

### Requirement: Show the selected configuration path
`synod config path [--config <path>]` SHALL print one absolute path followed by a newline without reading or modifying the file, launching an editor or starting MCP. Missing or empty override values SHALL fail with a diagnostic on stderr.

#### Scenario: Before setup
- **WHEN** a user runs `synod config path` with no configuration file
- **THEN** the command prints the absolute default path under their home directory and succeeds

#### Scenario: Relative override
- **WHEN** a user runs `synod config path --config ./team.toml`
- **THEN** the command resolves the file relative to the working directory even when no home directory is configured

### Requirement: Single self-contained response

Each successful result SHALL contain one minified JSON text item without a duplicate in `structuredContent`. Decoding SHALL reproduce the complete filtered v1 catalog, including descriptions, empty lists, duplicates and order. The server SHALL NOT sample, truncate, rerank or infer values.

#### Scenario: First call in a new session

- **WHEN** a client reads an indexed catalog for the first time
- **THEN** all choices can be resolved from the single text item without prior state, another call or network access
- **AND** no duplicate catalog appears in the MCP result

### Requirement: Response-local choices

The indexed form SHALL include a `choices` array of distinct retained candidate rows in first-use order. Each index SHALL be a zero-based integer addressing that array in the same response. Candidate identity SHALL include the exact full model identifier and the presence and value of effort.

#### Scenario: One model with distinct efforts and a repeated fallback

- **GIVEN** the first role lists `team/a` with effort `high`, without effort, with effort `low` and again with effort `high`
- **WHEN** Synod uses indexed rows
- **THEN** the choices are `[["team/a","high"],["team/a"],["team/a","low"]]`
- **AND** the role references `[0,1,2,0]`
- **AND** another role listing the same choices in reverse preference order references `[0,2,1,0]`

### Requirement: Positional rows

Compact rows SHALL declare `role_fields` in order with `name`, either `preferences` for inline rows or `choice_indices` for indexed rows, then optional `description`. Both forms SHALL declare `preference_fields` with `model` and optional `effort`. Missing trailing values SHALL be omitted. An unused optional column SHALL be omitted from its header.

#### Scenario: Optional values and an excluded provider

- **GIVEN** role `a` has no description and only disabled candidates, and role `b` has an explicitly empty description and one candidate `local/b` without effort
- **WHEN** Synod uses inline rows
- **THEN** the rows are `[["a",[]],["b",[["local/b"]],""]]`
- **AND** `preference_fields` is `["model"]`
- **AND** no disabled choice appears anywhere in the response

### Requirement: Adaptive snapshot encoding

In compact mode Synod SHALL compare v1 objects, inline rows and indexed rows using a deterministic local cost estimate that accounts for headers and tables. It SHALL retain v1 for an empty catalog, a tie with v1 or uncertain savings. It SHALL prefer inline rows when both compact forms offer the same estimated saving.

#### Scenario: Small catalog

- **WHEN** the server evaluates a single role `review` with one candidate `local/a` and no optional fields
- **THEN** it retains the smaller v1 object encoding

#### Scenario: Different preference orders

- **GIVEN** several roles reuse the same choices in different orders
- **WHEN** indexed rows have the lowest estimated cost by more than the selection margin
- **THEN** the response uses one choices table and each role keeps its own ordered indices

### Requirement: Cache one encoding per snapshot

The server SHALL select and cache one complete encoding at snapshot construction after validation and provider filtering. A refresh SHALL replace the encoded catalog and all references together.

#### Scenario: Snapshot refresh

- **GIVEN** a server has cached an indexed response
- **WHEN** a successful reload changes the catalog so inline rows are the clear lowest-cost encoding
- **THEN** the next call returns the complete new inline response without the old choices table
- **AND** repeated calls reuse identical text until the next accepted refresh or restart
- **AND** a failed refresh never installs a partially encoded snapshot
