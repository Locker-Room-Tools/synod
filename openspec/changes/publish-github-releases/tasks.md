# CI and release work

The local workflow passed actionlint and shell checks. A temporary SHA-256 repository supplied an isolated tag and main branch for packaging. All six binaries passed checksum verification. The macOS arm64 binary reported the expected version. A simulated release client exercised intact, incomplete, corrupt and duplicate drafts. GitHub-hosted and cross-platform checks remain open.

## 1. Continuous integration

- [ ] 1.1 Configure read-only PR checks for dev and main. Exercise formatting, vet, build, race tests and installer tests on a sample PR and verify that a failing test blocks success.
- [x] 1.2 Verify that PR jobs use pinned actions, receive no publish credentials and cannot write releases.
- [x] 1.3 Separate tag publication from reusable CI. Validate release branch versions and cover stable and invalid version examples.

## 2. Package and publish

- [x] 2.1 Gate publication on stable tags reachable from main and a passing test run. Exercise branch, prerelease and unrelated-commit rejection in a dry run.
- [x] 2.2 Cross-build every installer target with the tag embedded. Verify asset names, native version output, license, sample configuration and one checksum per binary.
- [ ] 2.3 Stage a draft release with the minimum required write permissions. Download and verify the assets before publishing. Exercise failed builds, partial uploads, checksum mismatches and duplicate tags without modifying public releases.
- [ ] 2.4 Test a clean installation, upgrade and cleanup against a controlled release fixture. Document release and recovery steps and verify no user configuration is changed.
