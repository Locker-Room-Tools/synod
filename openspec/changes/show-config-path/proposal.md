# Locate the active configuration path

## Why

Users need to locate the file for a specific invocation before creating or editing it.

## What Changes

Add a read-only CLI command using the server's path selection rules.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `role-catalog` — Report the selected path without opening the file.

## Impact

CLI, help text and documentation only. No MCP contract change.
