# Publish verified Synod binaries on GitHub

## Why

Users need a stable release location for installation and upgrades. A failed build or ordinary pull request must never replace a working release.

## What Changes

- Add GitHub Actions checks for pull requests and a separate manual release workflow for stable version branches.
- Build standalone binaries and publish the complete verified set to Locker-Room-Tools/synod on GitHub.
- Keep live release verification pending until the repository is ready for publication.

## Capabilities

### New Capabilities

- `release-pipeline` — Check contributions and publish a complete set of versioned binaries and SHA-256 checksums.

### Modified Capabilities

None.

## Impact

Only the release job receives write access. The workflow leaves repository visibility under maintainer control.
