# Release pipeline

## Context

The public release channel will be GitHub Releases for `Locker-Room-Tools/synod`. Client installations need the same asset names across versions.

## Goals / Non-Goals

Keep CI independent of publishing. Target standalone Go binaries with no package registry or background updater. Local verification uses isolated tags and simulated uploads. Publishing requires a stable release tag pushed to GitHub.

## Decisions

- Run tests with read-only permissions on pull requests into `dev` and `main`. Keep release credentials out of untrusted jobs. Pin external actions to reviewed immutable revisions.
- Build from the tested tag commit. Use the supported installer targets as the build matrix. Inject the exact tag into the binary and test the reported version.
- Stage all files before uploading a draft. Publish only after checking filenames, sizes and hashes against the complete manifest. Upload raw executables to avoid platform-specific archive extraction.
- Use one `checksums.txt` in standard SHA-256 sum format. Checksums protect against corrupt downloads. A compromised publisher could replace both binary and manifest.

## Risks / Trade-offs

A partially uploaded release can break updates. Keep failures in draft and verify downloaded assets before publication. Leave existing public tags and files intact. Roll forward with a new version for corrections.
