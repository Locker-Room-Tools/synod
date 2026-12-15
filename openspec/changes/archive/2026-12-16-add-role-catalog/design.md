# Design for the first Synod server

## Context

Synod has no existing executable or configuration to migrate. [ADR 0001](../../../../docs/adr/0001-lead-controls-execution.md) assigns execution to the lead. [ADR 0002](../../../../docs/adr/0002-user-defined-roles.md) lets users choose role names and rank candidates. This change specifies the [observable contract](specs/role-catalog/spec.md) for the first local client.

## Goals / Non-Goals

A user should be able to point two clients at the same file and get equivalent preferences with no provider setup. A lead should be able to read those preferences before seeing a particular subtask.

The server has no task classifier, risk policy, provider adapters or execution history. Whether the lead uses the returned preferences is a separate workflow experiment.

## Decisions

### Select one file at process startup

By default, resolve `.config/synod/synod.toml` under the user's home directory with Go's `os.UserHomeDir` and `filepath.Join`. This keeps preferences stable across working directories. For a different profile, launch `synod --config /path/to/synod.toml`. Resolve an explicit path independently of the default so a missing home directory cannot block an override. Read only the selected file. Merging files or silently falling back could reintroduce a provider the user meant to exclude.

Read, validate and filter once, then serve the resulting catalog until restart. This keeps repeated reads consistent and avoids a watcher or a reload policy for half-written files. A user who edits the file must restart the server and have the lead fetch the catalog again.

### Fail before starting the transport

Use a TOML decoder with strict field checking. Treat role and provider keys as user data. Check the known fields inside each table and validate every candidate before filtering. This catches misspelled provider switches and prevents a disabled candidate from hiding an error until the provider is re-enabled.

Write startup diagnostics to stderr. For candidate errors, include the path, role, one-based entry position and field, for example `prefs.toml — review, entry 2, effort must be a nonblank string`. Fail the whole load so a broken list cannot silently change the preferred executor.

### Build the catalog independently of MCP

Keep parsing and filtering in ordinary Go code that can run in offline tests. Split `model` at the first slash for provider lookup and preserve the original string in the result. Walk each array in input order. Keep empty arrays as `[]` so clients can distinguish an exhausted role from an unknown one. Omit absent optional fields.

Role names carry no priority. Compare fixture roles by name and candidates by position. The [README input](../../../../README.md#example) and [roadmap output](../../../../ROADMAP.md#example-catalog) form the first acceptance case.

### Return one plain JSON payload

Use the Go MCP SDK over stdio with a single read-only tool. Its input schema describes an empty object with no additional properties. Return the catalog as JSON in one MCP text content item. The lead can discover custom names and their candidates together without a separate lookup per role. Larger catalogs may eventually justify a more compact format.

## Risks / Trade-offs

- A client may hide startup diagnostics. Verify that running the same command directly explains a bad path or malformed file. Include this troubleshooting step in setup instructions.
- A listed model may be unavailable to the lead. Test the [standing instruction](../../../../ROADMAP.md#suggested-standing-instruction) with simulated outages and an explicit model requirement. The lead must respect project restrictions and report conflicts.
- An agent may ignore the catalog or delegate too much. Record its choices for a conversational task and an OpenSpec task separately from the server tests. Use synthetic inputs and no paid workers.
