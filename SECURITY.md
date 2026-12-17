# Security policy

## Reporting a vulnerability

Use [GitHub's private vulnerability report](https://github.com/Locker-Room-Tools/synod/security/advisories/new). Include the affected Synod version, operating system, impact and a minimal example with synthetic data. Keep credentials, private prompts and real project files out of reports. Please avoid public issues for undisclosed vulnerabilities.

## Local configuration

Use a configuration file you trust. Synod returns role descriptions, provider and model identifiers and effort settings to connected clients. Keep credentials and project secrets out of these fields. The lead remains responsible for honoring project restrictions and approving any delegation.

The MCP server reads local preferences. Installation and explicit updates download releases from GitHub. A managed stable server also checks for and installs newer releases in the background if the user opts in through the default catalog. Alternate catalogs cannot enable this behavior. Release checks do not send role preferences. Use a trusted checkout for the scripts. A checksum distributed with a release can detect a damaged download, but a publisher who controls both files can replace both.

## Plugin bootstrap

On first use the launcher may fetch the latest published server and checksums from GitHub. Before executing a local binary it rejects links and requires an empty receipt named `.synod-installed-<SHA256>` beside the binary. The digest is computed from its current bytes. This detects accidental replacements and unrecognized installations. Anyone with write access to the installation directory could replace both files. Use a private, trusted home directory.

## Maintainers

The [CodeQL workflow](.github/workflows/codeql.yml) scans Go, Python and GitHub Actions with `security-extended` on pushes and pull requests to `dev` and `main`. It also runs weekly on `main` and supports manual runs from the Actions tab.

Dependabot checks Go modules and workflow actions weekly. Security updates, secret scanning and push protection are enabled in the repository settings.

CI checks module integrity and runs [govulncheck](https://go.dev/doc/security/vuln/) on macOS, Linux and Windows for pull requests, manual releases and a weekly audit. Use an up-to-date Go toolchain when reproducing findings. The Go version in `go.mod` specifies the minimum language version.

The [release guide](docs/releasing.md) covers branch protection, CI permissions and release verification.
