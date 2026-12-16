# Release pipeline

## Purpose

Check contributions and publish complete, verifiable Synod releases for installer and update clients.

## ADDED Requirements

### Requirement: Pull request checks
Pull requests targeting `dev`, `main` or `release/*` SHALL run formatting, Go vet, build, tests and installer checks with read-only repository access. These jobs SHALL NOT publish assets or receive release credentials. CI SHALL validate any source or target branch under `release/` against `release/vMAJOR.MINOR.PATCH`.

#### Scenario: Release branch naming
- **WHEN** a pull request from `release/v0.0.1` targets `main`
- **THEN** the branch name passes validation and only CI runs

#### Scenario: Invalid release branch
- **WHEN** a pull request from `release/v0.0.1-rc.1` targets `main`
- **THEN** the release branch check fails

#### Scenario: An external contribution fails a test
- **WHEN** a pull request contains a failing test
- **THEN** the check fails and existing releases remain unchanged

### Requirement: Stable release assets
The release workflow SHALL accept only a stable `vMAJOR.MINOR.PATCH` tag on a commit reachable from main. It SHALL test the tagged code and build one executable per supported installation target. Each release SHALL include `checksums.txt`, the MIT license and the sample configuration.

#### Scenario: Release candidate
- **WHEN** a branch is pushed or a prerelease tag is created
- **THEN** the stable release channel remains unchanged

#### Scenario: Verified tag
- **WHEN** all tests and target builds succeed for an eligible tag
- **THEN** each binary reports that tag and its exact asset name appears once in the SHA-256 manifest

### Requirement: Complete publication
Only the publication job SHALL have release write permissions. The workflow SHALL verify the complete staged set before publishing and SHALL NOT overwrite published assets.

#### Scenario: Failed or partial upload
- **WHEN** any supported binary is absent or its staged digest differs from the manifest
- **THEN** publication fails and the previous stable release remains available

#### Scenario: Matching release
- **WHEN** the staged files match the expected target list and checksums
- **THEN** GitHub Releases exposes the complete stable release for the installer and updater
