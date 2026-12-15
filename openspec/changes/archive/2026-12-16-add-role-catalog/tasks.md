# Implement the v1 role catalog

## 1. Load and validate preferences

- [x] 1.1 Create the Go module and command entry point. Verify that `go build ./...` succeeds.
- [x] 1.2 Select `~/.config/synod/synod.toml` by default and accept an absolute or relative `--config` override. Test with a temporary home and a conflicting working-directory file. Verify that a missing override never falls back to the default.
- [x] 1.3 Decode and validate the TOML schema before filtering. Use table-driven tests for malformed TOML, unknown fields, wrong types, blank names, missing preferences, invalid model identifiers and invalid efforts on disabled providers. Check diagnostics for the role, one-based position and field where applicable.
- [x] 1.4 Add `synod.example.toml` with editable research, analysis, architecture, implementation, review and testing roles. Load the sample in a test and verify that renaming or removing a role requires no code changes.

## 2. Build the role catalog

- [x] 2.1 Preserve user-defined names, optional fields and candidate order. Test unfamiliar provider and effort values, model identifiers with additional slashes and multiple efforts for the same model.
- [x] 2.2 Filter exact provider matches across all roles. Check a disabled first choice, similarly named providers, the same model through two providers and empty lists before and after filtering. Verify that empty arrays serialize as `[]`.
- [x] 2.3 Turn the [README configuration](../../../../README.md#example) and [expected JSON](../../../../ROADMAP.md#example-catalog) into a regression case. Compare roles by name and each preference list in order.

## 3. Serve the catalog over MCP

- [x] 3.1 Connect the validated catalog to the Go MCP SDK over stdio. In an offline client test, discover exactly one read-only tool, call `synod_roles` with `{}` and compare the JSON text with the regression fixture. Verify that extra arguments fail and a subsequent valid call succeeds.
- [x] 3.2 Exercise the built executable with missing, unreadable and malformed files. Assert a nonzero exit, an actionable message on stderr, empty stdout and no file creation or modification.
- [x] 3.3 Test the process lifecycle offline without credentials or workers. Call twice with a file edit between calls, confirm the same result and verify the edit after restart. Check that stdout carries only MCP messages and the server writes no history.
- [x] 3.4 Run `go test ./...` and document verified build and Codex Desktop setup steps, default and override paths, restart behavior and failure diagnostics. Follow the documented steps with a synthetic file and confirm the client can retrieve its roles.

## 4. Check the lead workflow

- [x] 4.1 Try the [standing instruction](../../../../ROADMAP.md#suggested-standing-instruction) with a synthetic conversational request and an OpenSpec task. Simulate worker availability. Record whether the lead reads the catalog, keeps a small mapping with its feature, retains a high-risk design decision and picks an independent reviewer in preference order.
- [x] 4.2 Repeat with an unavailable preferred model, an unavailable required model, a project restriction and an empty candidate list. Record whether the lead uses an allowed alternative, keeps work local when permitted or reports a conflict. Document deviations separately from server failures. Use no paid workers or project files in either trial.
