---
title: Troubleshooting
description: Diagnose a missing tool, invalid catalog, stale preferences or unavailable model.
---

## The client cannot find synod_roles

Check that the client has exactly one Synod connection. For a direct connection, run the configured executable with its actual arguments in a terminal. A healthy server waits for MCP input. Press Ctrl+C to stop the manual process. If it exits with an error, check the reported file and line before reconnecting.

For a plugin, check the [launcher prerequisites](https://github.com/Locker-Room-Tools/synod/blob/main/docs/plugins.md#before-first-use). An unverified executable requires inspection before you move it or switch to a direct connection.

## Changes are missing

1. Run `synod config path` with the same `--config` option as the client, if any.
2. Save the correct file and run `synod reload` against that path.
3. Ask the lead to call `synod_roles` again and show the choices.

Invalid edits leave the last valid catalog in memory. If the directory is read-only, restart the server through the client after updating the file.

## A model disappeared

Check for a disabled provider in the catalog. Then verify that the client offers the exact model and effort. [Filtering](../fallbacks/) happens before the lead checks availability.

## No worker started

A catalog lookup only returns preferences. Confirm that the task permits delegation, the client can launch a worker and at least one choice is allowed.

If you still need help, [open an issue](https://github.com/Locker-Room-Tools/synod/issues/new) with your client, Synod version and a minimal example using invented IDs. Omit private paths and credentials.
