# Release checklist

## Before enabling publication

- Check author and committer addresses in the history intended for publication. Review old pull requests and tags separately.
- Enable private vulnerability reporting and secret scanning where supported. Verify that Dependabot alerts and security updates are active.
- Use rebase merging for pull requests. Require a pull request, resolved conversations, linear history and the successful CI jobs on `dev` and `main`. Set required approvals to zero for a solo maintainer. Block force pushes and branch deletion.
- Run a test pull request first and confirm the three platform checks named `Test (ubuntu-latest)`, `Test (macos-latest)` and `Test (windows-latest)` before making them required. Verify that a failing check prevents a merge. Restrict creation of stable release tags to release maintainers.

PRs into `dev`, `main` and `release/**` run native Linux and Windows tests for code changes. PRs limited to the documentation, branding and site paths listed in [CI](../.github/workflows/ci.yml) skip platform jobs. The [Pages workflow](../.github/workflows/pages.yml) checks website changes and deploys them from `main`. Scheduled and manual CI runs use Linux and Windows.

Only the manual **Release** workflow requests native macOS tests before packaging. The required macOS check is skipped on PRs, including promotion PRs from `release/**`. Merging a promotion can publish the website and update the plugin marketplace without creating a binary release.

## Prepare a plugin change

The Codex and Claude Code manifests share one plugin version. The [minimum server version](../plugins/synod/minimum-version) is independent. A compatible change to the standalone binary can ship without changing either manifest.

1. Push the integration branch. In **Actions → CI → Run workflow**, select that branch. Set `plugin_version` to `patch` for the next patch after the version on `main`, or specify a higher stable version such as `0.1.2`. When the branch already contains a newer version, choose an explicit version above the PR base.
2. Leave `plugin_minimum` empty to keep the current requirement. To raise it, publish the required binary release first and enter its stable tag, for example `v0.0.2`. CI checks the published release for all six platform binaries and `checksums.txt`.
3. Download the `plugin-patch` artifact. Apply it to the same checkout, inspect the diff and commit it with the integration change. CI has read-only repository access. It never pushes the patch, creates a tag or publishes binaries.

For example, dispatch from a clean integration branch that you have pushed. After the run finishes, substitute its numeric ID for `RUN_ID`.

```sh
gh workflow run ci.yml --ref "$(git branch --show-current)" -f plugin_version=0.1.2
out=$(mktemp -d)
gh run download RUN_ID -n plugin-patch -D "$out"
git apply --check "$out/plugin.patch"
git apply "$out/plugin.patch"
git diff -- plugins/synod
```

With both plugin inputs empty, CI checks versions without generating a patch. PRs compare the proposed package with the target branch. A change to `plugins/synod/` or either marketplace entry requires a higher version in **both** manifests. A plugin-only promotion goes through reviewed branches to `main`, the stable marketplace branch for both clients. It needs no Git tag or binary publication. Each client fetches the promoted version during its own [marketplace and plugin refresh](plugins.md#refresh-a-plugin). To roll back, promote the previous contents under a higher plugin version and keep the shared executable at its installed version.

## Cut a binary release

1. Create `release/vMAJOR.MINOR.PATCH` from the tested `dev` tree, for example `release/v0.1.0`. When the previous release was rebased, replay only the new commits onto `origin/main`. Verify that the resulting tree matches `dev`. Push and open a PR into `main`.
2. After CI and security checks pass, use **Rebase and merge**. Compare the updated `origin/main` tree with the reviewed PR head. Rebase can change commit IDs. GitHub automatically deletes the temporary release branch after merge. Bring any release fixes back to `dev` through a PR.
3. In **Actions → Release → Run workflow**, select `main` and enter the version as `vMAJOR.MINOR.PATCH`. A push or merge alone never starts publication. To publish the same version from the CLI, run

```sh
gh workflow run release.yml --ref main -f version=v0.1.0
```

The [manual workflow](../.github/workflows/release.yml) accepts only the current tip of `main` and rejects invalid or existing tags. It reruns CI and builds binaries for macOS, Linux and Windows on arm64 and amd64. Only the publishing job has write permission. It rechecks `main`, creates the tag on the tested commit, uploads a draft, downloads the assets and compares them against the build before publishing.

Check installation, `synod version`, `synod config path`, `synod update` and `synod cleanup` in isolated user profiles. Keep a test configuration in place across an upgrade and verify that the MCP client still reads it.

## Verify a published upgrade

Run the **CI** workflow manually with `upgrade_from` set to an older published stable tag. For example, use `v0.0.1` when testing an upgrade to `v0.0.2`. Leave the input empty for normal checks. This job downloads and runs public binaries, so choose a trusted branch and release. It never publishes artifacts to Releases.

Each Linux and Windows runner makes a temporary copy of its installer targeting the selected tag, installs under an isolated home, runs `synod update` against the latest release and verifies the backup before removing it with `synod cleanup`. It checks the original TOML after each command, then starts the upgraded server with an unreachable HTTPS proxy and reads the catalog over MCP. Review the reported versions and the named upgrade step on each runner. A passing fixture test alone does not establish a live upgrade.

## Recovery

If verification fails, inspect the run, tag and draft. Retry the workflow only when no tag was created. If a tag exists, keep any incomplete draft unpublished and use a new version. Never replace a published tag or binary. Correct an already published release with a new patch version.
