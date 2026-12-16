# Release checklist

## Before enabling publication

- Check author and committer addresses in the history intended for publication. Review old pull requests and tags separately.
- Enable private vulnerability reporting and secret scanning where supported. Verify that Dependabot alerts and security updates are active.
- Use rebase merging for pull requests. Require a pull request, resolved conversations, linear history and the successful CI jobs on `dev` and `main`. Set required approvals to zero for a solo maintainer. Block force pushes and branch deletion.
- Run a test pull request first and confirm the three matrix checks named `Test (ubuntu-latest)`, `Test (macos-latest)` and `Test (windows-latest)` before making them required. Verify that a failing check prevents a merge. Restrict creation of stable release tags to release maintainers.

## Cut a release

Merge the tested changes from `dev` into `main` through a pull request. Tag the reviewed commit using a stable version such as `v0.1.0`. Confirm that the tag resolves to the intended commit before pushing it.

The release workflow verifies ancestry, runs tests and builds binaries for macOS, Linux and Windows on arm64 and amd64. Only the publishing job has write permission. It uploads a draft, downloads the assets and compares them against the build before publishing.

Check installation, `synod version`, `synod config path`, `synod update` and `synod cleanup` in isolated user profiles. Keep a test configuration in place across an upgrade and verify that the MCP client still reads it.

## Recovery

A failed verification must leave a draft unpublished. Inspect the failed run and its assets before retrying. Never replace a published tag or binary. Correct an already published release with a new patch version.
