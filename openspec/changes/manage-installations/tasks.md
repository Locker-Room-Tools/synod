# Manage installed versions

## 1. Bootstrap

- [ ] 1.1 Define the stable executable path and implement version output independent of configuration. Verify a tagged build and a development build.
- [ ] 1.2 Implement shell and PowerShell installers. Exercise platform detection, checksum failure, config preservation, existing file and symlink collisions, and repeat invocation with local fixtures.
- [ ] 1.3 Document supported targets and installation paths. Test the documented steps with a staged release before announcing availability.

## 2. Maintain installed versions

- [ ] 2.1 Implement explicit self-update and test newer, current and older versions, missing checksums, failed activation and interrupted downloads.
- [ ] 2.2 Implement cleanup with tests for repeated execution, unrelated files, symlinks, active versions and retained backups. Document when a client restart is needed.
- [ ] 2.3 Exercise installation, update and cleanup in isolated homes on supported runners. Verify that MCP startup works offline and the same TOML file survives all three operations.
