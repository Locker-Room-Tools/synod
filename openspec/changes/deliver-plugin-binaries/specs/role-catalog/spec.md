## ADDED Requirements

### Requirement: Server guidance for lead agents

On successful MCP initialization Synod SHALL supply concise `instructions` describing when to consult `synod_roles`, reuse the current snapshot and respect explicit user choices and delegation permissions. The shared delegation skill SHALL explain ordered fallbacks and both response formats. Neither delivery mechanism SHALL grant permission to start agents, expose role data during initialization or change the tool contract.

#### Scenario: A client defers tool descriptions

- **WHEN** a client initializes Synod before loading the skill
- **THEN** the server guidance identifies the lookup tool, advises one lookup before model selection and explains when to refresh
- **AND** it contains no user catalog, provider credentials or command to launch a worker

#### Scenario: Explicit request only to inspect preferences

- **WHEN** the user asks to inspect the catalog
- **THEN** the skill directs the lead to report the choices without starting a worker
- **AND** the existing empty request and configured response encoding still apply

### Requirement: Optional user update settings

Synod SHALL accept an optional top-level `[updates]` table with boolean `enabled` defaulting to false and a positive duration string `interval` defaulting to `"24h"`. It SHALL validate the table on startup and reload, reject unknown keys and keep maintenance settings out of role results. Only the default user configuration at startup SHALL authorize a background check.

#### Scenario: Explicit settings

- **WHEN** the default user catalog contains `[updates]` with `enabled = true` and no interval
- **THEN** the installation uses a 24-hour check interval and returns unchanged role data

#### Scenario: Invalid interval

- **WHEN** a reload supplies a zero, negative or malformed duration
- **THEN** validation fails without replacing the last valid snapshot

#### Scenario: Alternate catalog

- **WHEN** a process starts using an explicit `--config` with updates enabled
- **THEN** it serves the selected roles without initiating installation-wide updates
