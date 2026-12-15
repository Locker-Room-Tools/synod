# Publish verified Synod binaries on GitHub

## Why

Users need a stable release location for installation and upgrades. A failed build or ordinary pull request must never replace a working release.

## What Changes

- Plan GitHub Actions checks for pull requests and a separate release workflow for stable version tags.
- Build standalone binaries and publish the complete verified set to Locker-Room-Tools/synod on GitHub.
- Keep this change pending until the server, installer and update commands are ready.

## Capabilities

### New Capabilities

- `release-pipeline` — Check contributions and publish a complete set of versioned binaries and SHA-256 checksums.

### Modified Capabilities

None.

## Impact

Future workflows will use GitHub-hosted runners and GitHub Releases. This proposal grants no publication rights, changes no repository visibility and creates no release.
