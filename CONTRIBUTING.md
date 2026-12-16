# Contributing to Synod

Use [issues](https://github.com/Locker-Room-Tools/synod/issues) for bugs and proposals. For a security concern, follow the [private reporting process](SECURITY.md). Use synthetic role names, models and paths when sharing examples.

## Run locally

Fork the repository, clone your fork and create a topic branch from `dev`. Use a current stable Go toolchain. From the repository root, run the following in a POSIX shell.

```sh
go mod verify
go build -o synod .
./synod config path --config ./synod.example.toml
go vet ./...
go test -race -count=1 ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

The path command prints the absolute sample path. To try the MCP server with a client, launch `./synod --config ./synod.example.toml` over stdio. The server waits for a client to initialize it. The process tests perform this handshake automatically.

## Prepare a pull request

- Keep the change focused. Explain the behavior, include a regression test for fixes and update user-facing examples when commands change.
- Run `gofmt` on changed Go files. Check that `gofmt -l .` prints nothing.
- For installer changes run `sh scripts/install_test.sh` on POSIX or `./scripts/install_test.ps1` in PowerShell 7 on Windows. For release changes run `bash scripts/release_test.sh` and `actionlint`.
- For contract changes update the relevant [OpenSpec change](openspec/changes) and run `openspec validate --all --strict`. Keep the default MCP response compatible. Test filtering, ordering, reloads and round trips for alternate encodings.
- Open a PR into `dev`. Describe the verification you ran and any platforms you could not test. Maintainers use rebase merging after checks pass.

Keep personal catalogs, credentials, generated binaries and local agent settings out of commits. The [release guide](docs/releasing.md) covers publication.
