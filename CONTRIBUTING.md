# Contributing to Synod

Use [issues](https://github.com/Locker-Room-Tools/synod/issues) for bugs and proposals. Describe the goal and acceptance criteria in the issue. For a security concern, follow the [private reporting process](SECURITY.md). Use synthetic role names, models and paths when sharing examples.

## Repository layout

- `cmd/synod/main.go` passes the build version and arguments to `internal/cli` and exits with its status.
- `internal/cli` parses arguments, renders terminal help and reports command results.
- `internal/server` serves MCP over stdio and coordinates catalog access and startup maintenance.
- `internal/catalog` parses the role configuration, encodes MCP responses and applies reloads.
- `internal/update` manages release downloads, installation, background checks and cleanup.
- `integration` tests the CLI and plugin lifecycle against built executables. Shared test helpers live in `internal/testutil`.

## Run locally

Fork the repository, clone your fork and branch from `dev`. Use `feature/<name>` for features and `bugfix/<name>` for fixes. Use a current stable Go toolchain. From the repository root, run the following in a POSIX shell.

```sh
go mod verify
go build -o synod ./cmd/synod
./synod config path --config ./synod.example.toml
go vet ./...
go test -race -count=1 ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

The path command prints the absolute sample path. To try the MCP server with a client, launch `./synod --config ./synod.example.toml` over stdio. The server waits for a client to initialize it. The process tests perform this handshake automatically.

## Website and documentation

The Astro landing page and Starlight guides live in [site/](site/). From that directory, use Node.js 24 and run `npm ci`, then `npm run dev`. Open the printed URL. Run `npm run check` and `npm test` before submitting changes. Use `npm run preview` to try the built search index.

Shared layouts, navigation, setup controls and release views come from [LRT Web Kit](https://github.com/Locker-Room-Tools/web-kit). Keep product artwork, copy and installation commands here. To upgrade, run `npm install --save-exact @locker-room-tools/web-kit@<version>` in `site/` with the published version and commit both package files.

Edit the guides in [site/src/content/docs/](site/src/content/docs/) alongside the corresponding CLI, plugin or MCP changes. Keep command examples consistent with the README and the repository guides in `docs/`. See [site artwork](site/ASSETS.md) before reusing graphics.

The [Pages workflow](.github/workflows/pages.yml) publishes the static build from `main`. The production site is served at [synod.lockertools.org](https://synod.lockertools.org/). To test a different URL, set `SITE_ORIGIN` and `SITE_BASE` (for example `SITE_BASE=/synod npm test`).

## Check plugin delivery

Use a checkout with the release tags and run `go test -run TestPluginCompatibility -v ./integration`. The first run downloads the dependencies pinned by the minimum release before building it offline. CI sets `SYNOD_REQUIRE_RELEASE_FIXTURES=1` so missing historical sources fail the test. A shallow clone without the tags skips those cases locally. Run `python3 scripts/plugin_version_test.py` for the manifest and minimum release checks.

With the native Codex and Claude Code clients from [CI](.github/workflows/ci.yml) on PATH, run `python3 scripts/client_smoke.py` (`python` on Windows). The script uses temporary profiles and a local marketplace. It redirects the installer in each disposable cache to a loopback release fixture for the first start, then restores the original installer for the offline check.

The command probes and client discovery results are separate. A trust or login notice leaves the corresponding client launch unverified. Keep that distinction in the PR and leave the user's trust settings alone.

## Prepare a pull request

- Use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) for each commit. CI checks non-merge headers such as `fix(cli): handle empty input` and `feat!: change the default format`. Rebase merging preserves them.
- Dependabot targets `dev` for version updates. Revisit the exclusions in `.github/dependabot.yml` when upgrading Go or Astro's TypeScript checker.
- Keep each PR small enough to review independently. For dependent changes, get feedback on each step before starting the next.
- Explain the behavior, include a regression test for fixes and update user-facing examples when commands change.
- Run `gofmt` on changed Go files. Check that `gofmt -l .` prints nothing.
- For installer changes run `sh scripts/install_test.sh` on POSIX or `./scripts/install_test.ps1` in PowerShell 7 on Windows. For release changes run `bash scripts/release_test.sh` and `actionlint`.
- For contract changes, link the issue and cover its acceptance criteria with tests. Keep the default MCP response compatible. Test filtering, ordering, reloads and round trips for alternate encodings.
- Open a PR into `dev`. Describe the verification you ran and any platforms you could not test. Maintainers use rebase merging after checks pass.

Keep personal catalogs, credentials, generated binaries and local agent settings out of commits. The [release guide](docs/releasing.md) covers publication.

## Website release notes

Synod reads the published GitHub Release body, including notes generated by GitHub. Publish as usual. The Pages workflow rebuilds after a successful Release workflow. The overview and changelog use the same published versions. Drafts stay private and pre-releases stay off the overview.

The first `npm run dev` or `npm test` in `site/` loads public release data from GitHub. Run `npm run releases` to refresh the ignored local cache. CI refreshes it on every build. The deployed pages need no API access. To refresh after editing an existing GitHub Release, rerun the website workflow on `main`.

A headline and short first paragraph in the original notes work best. No separate website entry is required. An optional `site/src/art/<tag>.astro` illustration appears only while that version is featured.
