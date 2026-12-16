## 1. Prove native launch before implementing downloads

- [ ] 1.1 Install both package variants from a local Git fixture into isolated client profiles. Check one server and one skill from outside the checkout with no global Synod on PATH.
- [ ] 1.2 Exercise the POSIX and PowerShell entries on the existing GitHub Actions matrix. On native Windows test extension resolution, paths with spaces, Unicode and stdin closure without Git Bash. Record supported client and shell versions. Resolve any host-specific command issue before shipping.
- [ ] 1.3 Run actual client discovery and MCP initialization where supported without model calls or credentials. Require separate evidence for any client blocked by login or trust. Never relax trust settings to make CI pass.

## 2. Acquire one verified release

- [ ] 2.1 Define a shell-readable pin and common fixtures for all six asset names, unsupported hosts, invalid tags, duplicate or missing hashes and architecture aliases.
- [ ] 2.2 Implement package-relative launchers and client-specific versioned caches. Verify local bytes, stage bounded HTTPS downloads, validate SHA-256, publish atomically and start the pinned server with `--compact`. Keep diagnostics off stdout.
- [ ] 2.3 Test corrupt or interrupted transfers, offline misses, concurrent starts, link and reparse-point collisions, failed activation and offline hits. Verify a real initialize, tool listing and role lookup on each native runner.
- [ ] 2.4 Test a changed binary, a skill-only update, rollback and safe offline cleanup with different client pins, locked files and unrelated entries. Recheck standalone update, cleanup and catalog preservation without any plugins.

## 3. Guide the lead

- [ ] 3.1 Return concise MCP initialization instructions, align the shared skill and test both response modes, explicit choices, inspection-only requests and refresh guidance. Preserve missing-file diagnostics and never edit user instructions.

## 4. Deliver and verify the plugin update

- [ ] 4.1 Generate candidate pin metadata alongside the existing manual release process. Test prevention of promotion for drafts, failed publication, missing assets and digest mismatches. Keep PR checks read-only.
- [ ] 4.2 Document and exercise the reviewed pin and package version update with a local marketplace fixture. Prove the documented source delivers a new pin only after the referenced release is available.
- [ ] 4.3 Document install, first-run prerequisites, network access, cold start timeout, client refresh, offline restart, rollback, migration from direct MCP and removal for each client. Include independent standalone `synod update` instructions.
- [ ] 4.4 Run `openspec validate --all --strict`, existing installer and release tests, Go tests and workflow linting. Record the platform and client evidence, including unverified checks.
