## ADDED Requirements

### Requirement: Verified plugin release metadata

The release pipeline SHALL generate a candidate plugin pin from the tested tag and validated SHA-256 entries for all six release binaries. The marketplace SHALL advertise a changed pin only after successful release publication and verification against the published assets. A pin change SHALL advance both client package versions together through the protected review flow. The pipeline SHALL preserve manual dispatch and existing release permissions.

#### Scenario: Promote a published release

- **WHEN** publication succeeds and each target matches the candidate manifest
- **THEN** maintainers can promote the exact tag and six digests together with the plugin manifests in the Synod repository
- **AND** the marketplace requires neither committed native binaries nor per-platform branches

#### Scenario: Publication failure or mismatch

- **WHEN** a release is still a draft, an asset is missing or its published digest differs
- **THEN** promotion fails and the marketplace continues referencing the previous verified release

### Requirement: Cross-platform plugin checks

Read-only GitHub Actions checks SHALL exercise installed plugin commands on Linux, macOS and native Windows with isolated user directories, local release fixtures and no production credentials. Checks SHALL distinguish actual client launch evidence from platform mapping and standalone script tests.

#### Scenario: Client starts the installed command

- **WHEN** the integration checks exercise each client on its native runner
- **THEN** they verify discovery, command resolution from outside the checkout, MCP initialization and a compact role lookup after a cold start and an offline restart
- **AND** a skipped or trust-blocked client launch is reported as unverified, never as a passing end-to-end check

#### Scenario: Native Windows path or stream regression

- **WHEN** a launcher requires a POSIX shell on Windows, fails to resolve a path containing spaces or corrupts a UTF-8 MCP message
- **THEN** the Windows check fails even if the PowerShell script works when invoked directly
