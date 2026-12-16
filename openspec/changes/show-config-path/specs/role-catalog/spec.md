# Locate configuration

## ADDED Requirements

### Requirement: Show the selected configuration path
`synod config path [--config <path>]` SHALL print one absolute path followed by a newline without reading or modifying the file, launching an editor or starting MCP. Missing or empty override values SHALL fail with a diagnostic on stderr.

#### Scenario: Before setup
- **WHEN** a user runs `synod config path` with no configuration file
- **THEN** the command prints the absolute default path under their home directory and succeeds

#### Scenario: Relative override
- **WHEN** a user runs `synod config path --config ./team.toml`
- **THEN** the command resolves the file relative to the working directory even when no home directory is configured
