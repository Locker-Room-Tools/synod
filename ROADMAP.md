# Synod roadmap

Synod gives a lead agent an ordered list of model preferences in one local MCP call. The lead decides whether to delegate. See the [setup guide](docs/setup.md) and [latest stable release](https://github.com/Locker-Room-Tools/synod/releases/latest).

## Shipped in v0.1.0

- [Catalog](README.md#example) with user-defined roles, provider exclusions, ordered fallbacks, explicit reloads and optional [compact responses](README.md#compact-responses).
- [Codex and Claude Code plugins](docs/plugins.md) that bootstrap a shared executable. [Standalone clients](docs/agents.md) can register Synod directly and use the same optional skill.
- [Verified installation](docs/installation.md) for six platform and architecture combinations, manual or opt-in background updates, and cleanup that keeps a rollback copy.
- [Manual publication](docs/releasing.md) from the tip of `main`. The [v0.1.0 release run](https://github.com/Locker-Room-Tools/synod/actions/runs/49912010021) built and verified the published artifacts.

## v0.1.1 scope

- Document and test one-line installation through curl and PowerShell.
- Separate catalog, update and integration test packages while keeping the CLI and MCP contract stable.
- Require CodeQL on pull requests into both `dev` and `main`.

## Next checks

- [ ] Verify an upgrade from v0.1.0 to v0.1.1 on Linux, Windows and macOS after publication. Check the original TOML, rollback copy and offline role lookup.
- [ ] Try an authorized delegation in Claude Code with an unavailable first choice. Record the selected fallback and whether the client applied its effort.

## Other agent clients

[OpenCode 2.3.0](https://github.com/Locker-Room-Tools/synod/issues/16) called `synod_roles` with and without the optional skill. A local provider fixture requested the call and received the ordered preferences. No worker ran. The [OpenCode guide](docs/agents.md#opencode) covers model variants and restrictions on overriding a subagent's model.

## V1 milestones

V1 loads `~/.config/synod/synod.toml` or the file selected by `--config` at startup. Edits take effect after a server restart or an [explicit reload](README.md#refresh-running-servers). Invalid configurations stop startup with a diagnostic on stderr. A role with all candidates disabled keeps its name and an empty preference list.

## 1. Load and validate preferences

- [x] Create the Go module and a `synod.example.toml` with editable examples for research, analysis, architecture, implementation, review and testing. Every example role can be renamed or removed.
- [x] Load a local TOML file and validate its structure. Report the affected role and entry for malformed candidates. Reject malformed input before serving a partial catalog.
- [x] Cover custom roles, omitted descriptions and efforts, unfamiliar identifiers and the same model with different efforts in offline tests.

## 2. Build the role catalog

- [x] Remove explicitly disabled providers from every role while preserving the order of the remaining candidates.
- [x] Test a disabled first choice, the same model through two providers and a role with no eligible candidates. Never invent a fallback.
- [x] Load the [example configuration](README.md#example) as a test fixture and verify that it produces the [expected catalog](#example-catalog).

## 3. Expose one read-only MCP tool

- [x] Expose `synod_roles` through the Go MCP SDK over standard input and output (stdio).
- [x] Run an offline smoke test that starts the server, discovers the tool and calls it with `{}`. Verify that the result matches the fixture and diagnostics stay off protocol output.
- [x] Document verified build steps, configuration path selection and client setup for Codex Desktop.

## 4. Verify the lead workflow

- [x] Try the [standing instruction](#suggested-standing-instruction) with synthetic tasks and simulated provider availability.
- [x] Check that the lead can keep a small mapping change inside a feature, retain a high-risk design decision and select a separate reviewer in preference order.
- [x] Check that the lead reports an unavailable required model and handles an empty candidate list without bypassing restrictions.
- [x] Record when the lead consults or ignores the catalog. Run these checks without launching paid workers or sending project files to providers.

## Beyond v1

Local SQLite history could later help a user compare outcomes by project, role, actual provider, model and effort. Useful signals include elapsed time, retries, usage, rework, automated checks and the lead's verdict. Keep prompts, source code and secrets out of that history. Any adaptive ranking would need enough comparable observations to justify changing the user's order.

## Compact response experiments

Synod collects no statistics. The optional [compact mode](README.md#compact-responses) compares v1 objects, inline rows and a response-local table of model and effort pairs. The [Synapse response format](https://github.com/Locker-Room-Tools/synapse/blob/99a123c2e5140d0a485561ecb0b9ba2f325f803b/docs/tools.md#L116-L131) inspired the initial experiments below.

Exploratory counts use `o200k_base` on minified tool text, including the field names and tables. The second fixture uses the same six roles with the same three ordered choices per role.

| Fixture | V1 | Rows | Rows + model IDs | Rows + model and effort IDs |
| --- | ---: | ---: | ---: | ---: |
| `synod.example.toml`, 8 preferences | 192 | 153 | 151 | 158 |
| Repeated choices, 18 preferences | 297 | 227 | 190 | 181 |

Keep v1 as the default for clients that rely on role objects.

## V1 verification examples

### Example catalog

For the [README example](README.md#example), the default JSON result of calling `synod_roles` with `{}` is shown below. Only the order within each preference list carries priority.

```json
{
  "roles": [
    {
      "name": "backend-review",
      "description": "Review backend changes for regressions and broken contracts.",
      "preferences": [
        { "model": "primary/reasoner", "effort": "xhigh" },
        { "model": "local/reviewer" }
      ]
    },
    {
      "name": "implementation",
      "preferences": [
        { "model": "primary/reasoner", "effort": "medium" }
      ]
    }
  ]
}
```

### Suggested standing instruction

> Read `synod_roles` once at the start of the session. Use the role names and descriptions to match independent work to my preferences. Delegate only when the expected benefit justifies the handoff and review. Respect explicit requirements and project restrictions. Skip unavailable candidates when alternatives are allowed. If no suitable candidate remains, keep the work local when permitted or explain the conflict. Verify delegated results before integrating them.
