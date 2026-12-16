# Compact role catalog responses

## MODIFIED Requirements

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

## ADDED Requirements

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
