# Install and maintain Synod

The release channel is planned. Until a stable release is available, follow [Build from source](../README.md#build-from-source). Development builds report `dev` and cannot update themselves.

## Install a release

Once a release exists, run the script from a trusted checkout. It downloads the latest stable binary and `checksums.txt` from [Locker-Room-Tools/synod](https://github.com/Locker-Room-Tools/synod/releases), checks the SHA-256 digest and refuses to replace an existing destination.

| Platform | Command | Installed path |
| --- | --- | --- |
| macOS or Linux, arm64 or amd64 | `sh scripts/install.sh` | `~/.local/bin/synod` |
| Windows, arm64 or amd64, PowerShell 7+ | `pwsh -File scripts/install.ps1` | `$HOME\.local\bin\synod.exe` |

The shell script requires curl and either sha256sum or shasum. Use ordinary directories for `.local` and `.local/bin`. The scripts leave your shell profile and configuration alone.

Run `synod config path` to locate the configuration. If it does not exist, create its parent directory and copy [synod.example.toml](../synod.example.toml) to the printed path. Edit the placeholder models. Register the installed path as the MCP command. For example, on macOS and Linux run `codex mcp add synod -- "$HOME/.local/bin/synod"`.

## Maintain an installation

Use the full path from the table if the directory is outside your shell's search path.

- `synod version` prints the running build version without opening the configuration.
- `synod update` checks GitHub for a newer stable release, verifies the download and saves the previous binary under `~/.local/bin/.synod-backups/`. Restart the MCP server through the client to run the new binary.
- `synod cleanup` removes all verified inactive backups, including the rollback copy. Run it only when you no longer need that copy.

On MCP startup, a managed stable release makes one offline cleanup attempt in the background. It keeps the highest verified version below the running version. For example, when running `v1.9.0` with backups of `v1.8.9` and `v1.8.10`, Synod keeps `v1.8.10`. A busy installation or locked file can wait until the next start. No scheduler runs between sessions.

Cleanup checks the ownership marker and SHA-256 digest before deleting a backup. It skips unrelated files, symbolic links and modified binaries. Development builds and copies outside the managed installation skip automatic cleanup.

If activation fails because the executable is locked, close clients running Synod and retry. A checksum downloaded alongside the binary detects transfer errors. It cannot establish trust in the release publisher.
