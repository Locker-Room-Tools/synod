# CI and release work

The [Windows race test failure](https://github.com/Locker-Room-Tools/synod/actions/runs/49776366979) failed a required check. The [dev PR](https://github.com/Locker-Room-Tools/synod/pull/7) and [main PR](https://github.com/Locker-Room-Tools/synod/pull/8) passed all three required jobs. Both branches enforce those checks.

The [manual v0.0.2 run](https://github.com/Locker-Room-Tools/synod/actions/runs/49796847837) tested, packaged, downloaded and compared the draft before publishing. All six published binaries matched the checksum manifest. An isolated simulation of the publish step accepted an intact draft and rejected missing build output, a duplicate tag, a partial download and a bad checksum.

On macOS arm64, a clean install and a separate v0.0.1 to v0.0.2 upgrade succeeded in temporary homes. Cleanup removed the previous binary and preserved the configuration byte for byte. Remaining native installation tests are tracked in the installation change.

## 1. Continuous integration

- [x] 1.1 Configure read-only PR checks for dev and main. Exercise formatting, vet, build, race tests and installer tests on a sample PR and verify that a failing test blocks success.
- [x] 1.2 Verify that PR jobs use pinned actions, receive no publish credentials and cannot write releases.
- [x] 1.3 Separate tag publication from reusable CI. Validate release branch versions and cover stable and invalid version examples.

## 2. Package and publish

- [x] 2.1 Gate publication on stable release branches at the tip of main and a passing test run. Exercise branch, prerelease and unrelated-commit rejection in a dry run.
- [x] 2.2 Cross-build every installer target with the tag embedded. Verify asset names, native version output, license, sample configuration and one checksum per binary.
- [x] 2.3 Stage a draft release with the minimum required write permissions. Download and verify the assets before publishing. Exercise failed builds, partial uploads, checksum mismatches and duplicate tags without modifying public releases.
- [x] 2.4 Test a clean installation, upgrade and cleanup against a controlled release fixture. Document release and recovery steps and verify no user configuration is changed.
