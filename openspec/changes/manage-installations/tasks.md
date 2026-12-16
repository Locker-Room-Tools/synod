# Manage installed versions

The [implementation](https://github.com/Locker-Room-Tools/synod/pull/4) passed offline fixture tests on macOS, including PowerShell with simulated Windows platform detection. Native release checks remain open.

## 1. Bootstrap

- [x] 1.1 Define the stable executable path and implement version output independent of configuration. Verify a tagged build and a development build.
- [x] 1.2 Implement shell and PowerShell installers. Exercise platform detection, checksum failure, config preservation, existing file and symlink collisions, and repeat invocation with local fixtures.
- [ ] 1.3 Document supported targets and installation paths. Test the documented steps with a staged release before announcing availability.

## 2. Maintain installed versions

- [x] 2.1 Implement explicit self-update and test newer, current and older versions, missing checksums, failed activation and interrupted downloads.
- [x] 2.2 Implement cleanup with tests for repeated execution, unrelated files, symlinks, active versions and retained backups. Document when a client restart is needed.
- [ ] 2.3 Exercise installation, update and cleanup in isolated homes on supported runners. Verify that MCP startup works offline and the same TOML file survives all three operations.
- [x] 2.4 Exercise background cleanup with a tagged server, lock contention, a retry on restart, numeric version ordering and modified backups.
