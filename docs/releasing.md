# Release checklist

## Before enabling publication

- Check author and committer addresses in the history intended for publication. Review old pull requests and tags separately.
- Enable private vulnerability reporting and secret scanning where supported. Verify that Dependabot alerts and security updates are active.
- Use rebase merging for pull requests. Require a pull request, resolved conversations, linear history and the successful CI jobs on `dev` and `main`. Set required approvals to zero for a solo maintainer. Block force pushes and branch deletion.
- Run a test pull request first and confirm the three matrix checks named `Test (ubuntu-latest)`, `Test (macos-latest)` and `Test (windows-latest)` before making them required. Verify that a failing check prevents a merge. Restrict creation of stable release tags to release maintainers.

## Cut a release

1. Branch from the tested `dev` commit using `release/vMAJOR.MINOR.PATCH`, for example `release/v0.0.1`. Push the branch and open a pull request into `main`. CI checks the version in the branch name. Branch pushes never publish a release.
2. After all checks pass, use **Rebase and merge**. Bring any release fixes back to `dev` through a pull request.
3. Fetch `origin/main` and identify the resulting commit on `main`. Rebase changes commit IDs. Tag that commit with the version from the branch name, for example `v0.0.1`. Verify the tag target and push only that tag to start the [Release workflow](../.github/workflows/release.yml).

The release workflow verifies ancestry, runs tests and builds binaries for macOS, Linux and Windows on arm64 and amd64. Only the publishing job has write permission. It uploads a draft, downloads the assets and compares them against the build before publishing.

Check installation, `synod version`, `synod config path`, `synod update` and `synod cleanup` in isolated user profiles. Keep a test configuration in place across an upgrade and verify that the MCP client still reads it.

## Recovery

A failed verification must leave a draft unpublished. Inspect the failed run and its assets before retrying. Never replace a published tag or binary. Correct an already published release with a new patch version.
