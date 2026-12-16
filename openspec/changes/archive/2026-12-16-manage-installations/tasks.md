# Manage installed versions

[CI](https://github.com/Locker-Room-Tools/synod/pull/8) ran installer fixtures on macOS, Linux and Windows. On macOS arm64 the documented installer also passed with staged v0.0.2 assets. A live upgrade from v0.0.1, cleanup and a repeat update preserved the TOML file. [The native upgrade run](https://github.com/Locker-Room-Tools/synod/actions/runs/49826967904) verified the published v0.0.1 to v0.0.2 upgrade, backup cleanup and MCP catalog read with an unreachable HTTPS proxy on Linux and Windows. Each command preserved the original TOML.

## 1. Bootstrap

- [x] 1.1 Define the stable executable path and implement version output independent of configuration. Verify a tagged build and a development build.
- [x] 1.2 Implement shell and PowerShell installers. Exercise platform detection, checksum failure, config preservation, existing file and symlink collisions, and repeat invocation with local fixtures.
- [x] 1.3 Document supported targets and installation paths. Test the documented steps with a staged release before announcing availability.

## 2. Maintain installed versions

- [x] 2.1 Implement explicit self-update and test newer, current and older versions, missing checksums, failed activation and interrupted downloads.
- [x] 2.2 Implement cleanup with tests for repeated execution, unrelated files, symlinks, active versions and retained backups. Document when a client restart is needed.
- [x] 2.3 Exercise installation, update and cleanup in isolated homes on supported runners. Verify that MCP startup works offline and the same TOML file survives all three operations.
- [x] 2.4 Exercise background cleanup with a tagged server, lock contention, a retry on restart, numeric version ordering and modified backups.
