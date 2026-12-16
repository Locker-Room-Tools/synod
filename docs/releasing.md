# Release checklist

## Before enabling publication

- Check author and committer addresses in the history intended for publication. Review old pull requests and tags separately.
- Enable private vulnerability reporting and secret scanning where supported. Verify that Dependabot alerts and security updates are active.
- Use rebase merging for pull requests. Require a pull request, resolved conversations, linear history and the successful CI jobs on `dev` and `main`. Set required approvals to zero for a solo maintainer. Block force pushes and branch deletion.
- Run a test pull request first and confirm the three matrix checks named `Test (ubuntu-latest)`, `Test (macos-latest)` and `Test (windows-latest)` before making them required. Verify that a failing check prevents a merge. Restrict creation of stable release tags to release maintainers.

## Cut a release

1. Create `release/vMAJOR.MINOR.PATCH` from the tested `dev` tree, for example `release/v0.0.2`. When the previous release was rebased, replay only the new commits onto `origin/main`. Verify that the resulting tree matches `dev`. Push and open a PR into `main`.
2. After CI and security checks pass, use **Rebase and merge**. Fetch `origin/main` and compare the trees again. Rebase can change commit IDs. GitHub deletes merged branches in this repository. Recreate the release branch from the resulting main commit and keep it for version tracking. Stop if a different branch already occupies that name.
3. In **Actions → Release → Run workflow**, select that release branch. The version comes from the branch name. The equivalent CLI command for this example is `gh workflow run release.yml --ref release/v0.0.2`. A push alone never starts publication.

The [manual workflow](../.github/workflows/release.yml) rejects existing tags and requires the selected commit to equal the tip of `main`. It reruns CI and builds binaries for macOS, Linux and Windows on arm64 and amd64. Only the publishing job has write permission. It rechecks `main`, creates the tag on the tested commit, uploads a draft, downloads the assets and compares them against the build before publishing.

Check installation, `synod version`, `synod config path`, `synod update` and `synod cleanup` in isolated user profiles. Keep a test configuration in place across an upgrade and verify that the MCP client still reads it.

## Verify a published upgrade

Run the **CI** workflow manually with `upgrade_from` set to an older published stable tag. For example, use `v0.0.1` when testing an upgrade to `v0.0.2`. Leave the input empty for normal checks. This job downloads and runs public binaries, so choose a trusted branch and release. It never publishes artifacts to Releases.

Each native runner makes a temporary copy of its installer targeting the selected tag, installs under an isolated home, runs `synod update` against the latest release and verifies the backup before removing it with `synod cleanup`. It checks the original TOML after each command, then starts the upgraded server with an unreachable HTTPS proxy and reads the catalog over MCP. Review the reported versions and the named upgrade step on each runner. A passing fixture test alone does not establish a live upgrade.

## Recovery

If verification fails, inspect the run, tag and draft. Retry the workflow only when no tag was created. If a tag exists, keep any incomplete draft unpublished and use a new version. Never replace a published tag or binary. Correct an already published release with a new patch version.
