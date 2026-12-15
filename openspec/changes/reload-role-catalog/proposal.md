# Refresh the catalog without disconnecting clients

## Why

Different MCP clients can start independent Synod processes against the same file. Users need to apply an edit to those cached catalogs without finding and restarting each client.

## What Changes

- Add `synod reload [--config <path>]` to validate an edit and notify processes using that path.
- Refresh the in-memory catalog on the next tool call. Keep the existing tool name, arguments, JSON and stdio connection.
- Leave ordinary edits invisible until the user explicitly reloads or restarts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `role-catalog` — Extend the lifetime of a cached catalog with an explicit refresh operation.

## Impact

Only the reload command needs write access beside the selected file. Servers need no process registry, network listener or credentials. A client that has already copied the catalog must call `synod_roles` again.
