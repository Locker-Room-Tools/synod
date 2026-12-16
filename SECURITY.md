# Security policy

## Reporting a vulnerability

Use **Security → Report a vulnerability** on GitHub if available. Otherwise, ask a maintainer for a private reporting channel without posting sensitive details. Include the affected Synod version, operating system, impact and a minimal example with synthetic data. Keep credentials, private prompts and real project files out of reports.

## Local configuration

Use a configuration file you trust. Synod returns role descriptions, provider and model identifiers and effort settings to connected clients. Keep credentials and project secrets out of these fields. The lead remains responsible for honoring project restrictions and approving any delegation.

The MCP server reads local preferences. Only the explicit update command and the installation scripts need release downloads. Use a trusted checkout for the scripts. A checksum distributed with a release can detect a damaged download, but a publisher who controls both files can replace both.

## Maintainers

The [release guide](docs/releasing.md) covers branch protection, CI permissions and release verification.
