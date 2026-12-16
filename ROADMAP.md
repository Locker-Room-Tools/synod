# Synod roadmap

The goal for v1 is to let a lead agent read a user's role preferences in one local MCP call. The first client to test is Codex Desktop. See the [README](README.md) for the intended workflow.

## First OpenSpec change

The [role catalog proposal](openspec/changes/archive/2026-12-16-add-role-catalog/proposal.md) covers the four milestones below. See the [requirements and scenarios](openspec/specs/role-catalog/spec.md) and [implementation tasks](openspec/changes/archive/2026-12-16-add-role-catalog/tasks.md).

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

- [x] Try the [standing instruction](#suggested-standing-instruction) with both a conversational request and an OpenSpec task using synthetic examples and simulated provider availability.
- [x] Check that the lead can keep a small mapping change inside a feature, retain a high-risk design decision and select a separate reviewer in preference order.
- [x] Check that the lead reports an unavailable required model and handles an empty candidate list without bypassing restrictions.
- [x] Record when the lead consults or ignores the catalog. Run these checks without launching paid workers or sending project files to providers.

See the [manual workflow trial](openspec/changes/archive/2026-12-16-add-role-catalog/workflow-trial.md) for what we checked and the limits of the simulation.

## Distribution

- [x] Add [per-user installers](docs/installation.md), explicit self-update and cleanup of verified backups.
- [x] Prune older verified backups on MCP startup while keeping the most recent usable previous version.
- [ ] Verify the complete install and update cycle on macOS, Linux and Windows with staged release binaries.
- [x] Prepare [PR checks](.github/workflows/ci.yml), a separate [release workflow](.github/workflows/release.yml) and the [release checklist](docs/releasing.md).
- [ ] Verify branch protection and the release workflow on GitHub before announcing downloads.

## Beyond v1

Local SQLite history could later help a user compare outcomes by project, role, actual provider, model and effort. Useful signals include elapsed time, retries, usage, rework, automated checks and the lead's verdict. Keep prompts, source code and secrets out of that history. Any adaptive ranking would need enough comparable observations to justify changing the user's order.

V1 uses plain JSON and collects no statistics. Evaluate a compact response after the first release. Compare positional rows with shared field names and optional model and effort tables, following the [Synapse response format](https://github.com/Locker-Room-Tools/synapse/blob/99a123c2e5140d0a485561ecb0b9ba2f325f803b/docs/tools.md#L116-L131).

Exploratory counts use `o200k_base` on minified tool text, including the field names and tables. The second fixture uses the same six roles with the same three ordered choices per role.

| Fixture | V1 | Rows | Rows + model IDs | Rows + model and effort IDs |
| --- | ---: | ---: | ---: | ---: |
| `synod.example.toml`, 8 preferences | 192 | 153 | 151 | 158 |
| Repeated choices, 18 preferences | 297 | 227 | 190 | 181 |

Before changing the contract, measure agent selection accuracy and total tokens including tool instructions. Check that order, missing effort, empty lists and different efforts for one model survive decoding. Keep each response self-contained across reloads.

## V1 verification examples

### Example catalog

For the [README example](README.md#example), the proposed JSON result of calling `synod_roles` with `{}` is shown below. Only the order within each preference list carries priority.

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
