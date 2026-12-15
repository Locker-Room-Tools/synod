# Share model preferences through a local role catalog

## Why

People who work across several subscriptions repeatedly tell their lead agent which model and reasoning effort to use for a review, an implementation or another independent task. One portable file lets them express that preference once while the lead keeps control of the work.

## What Changes

- Let users define their own roles, optional descriptions and ordered model choices in TOML.
- Exclude disabled providers across all roles without changing the saved lists.
- Give the lead the entire catalog in one read-only `synod_roles` call over MCP stdio.
- Document and try a standing instruction for both conversational requests and OpenSpec tasks.

## Capabilities

### New Capabilities

- `role-catalog` — Load and validate local preferences, filter disabled providers and expose the resulting roles to a lead agent.

### Modified Capabilities

None.

## Impact

This is Synod's first executable. The implementation will introduce a Go module, a TOML parser, the Go MCP SDK, example configuration and offline tests. Codex Desktop is the first client for the [workflow trial](../../../../ROADMAP.md#4-verify-the-lead-workflow).

The [lead controls execution](../../../../docs/adr/0001-lead-controls-execution.md). Synod needs no provider integration or credentials. Usage tracking, adaptive ranking and response compression are outside v1.
