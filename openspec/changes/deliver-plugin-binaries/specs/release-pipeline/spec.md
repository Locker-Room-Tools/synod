## ADDED Requirements

### Requirement: Independent integration versioning

CI SHALL prepare one monotonically increasing stable plugin version for both client manifests, independent of the Synod binary version. The package SHALL declare one minimum compatible published Synod release. Read-only checks SHALL reject inconsistent manifests, unversioned package changes and an unavailable minimum. Promotion SHALL follow the protected Git review flow in the Synod repository. Binary releases SHALL retain their manual dispatch and existing permissions.

#### Scenario: Skill-only release

- **WHEN** a skill changes and CI prepares a patch release
- **THEN** the generated patch advances both manifests to the same next patch version and retains the compatible minimum
- **AND** rerunning preparation with the same inputs produces the same patch
- **AND** the reviewed package can reach the stable marketplace without a Go tag or binary release

#### Scenario: Invalid promotion

- **WHEN** the versions differ, the changed package reuses or lowers the released version, or the minimum refers to a draft or incomplete release
- **THEN** the check fails before promotion and the previous marketplace package remains available

#### Scenario: Binary-only release

- **WHEN** a compatible standalone fix ships with unchanged integration files
- **THEN** neither client manifest requires a version bump and the existing plugin continues working with the updated executable

#### Scenario: Client adoption and rollback

- **WHEN** one client refreshes after a new package reaches the stable marketplace
- **THEN** that client can load the new version without changing the other client's package or shared executable
- **AND** a corrective package can restore earlier integration behavior with a higher version

### Requirement: Cross-platform plugin checks

Read-only GitHub Actions checks SHALL exercise installed plugin commands on Linux, macOS and native Windows with isolated user directories, local release fixtures and no production credentials. Checks SHALL distinguish actual client launch evidence from platform mapping and standalone script tests.

#### Scenario: Client starts the installed command

- **WHEN** the integration checks exercise each client on its native runner
- **THEN** they verify discovery, command resolution from outside the checkout, MCP initialization and a compact role lookup after a cold start and an offline restart
- **AND** a skipped or trust-blocked client launch is reported as unverified, never as a passing end-to-end check

#### Scenario: Native Windows path or stream regression

- **WHEN** a launcher requires a POSIX shell on Windows, fails to resolve a path containing spaces or corrupts a UTF-8 MCP message
- **THEN** the Windows check fails even if the PowerShell script works when invoked directly
