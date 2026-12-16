# Explicit catalog refresh

## Context

The MCP client owns the stdio process. Killing it can break an active session and provides no portable guarantee that the client will relaunch it.

## Goals / Non-Goals

Refresh all running instances using the same configuration path without adding a second tool or rereading TOML on each call. Exclude automatic watching, machine-wide process control and remote configuration.

## Decisions

- Reuse the startup path selection and validation rules. After validation, atomically replace a small private file named `<config>.synod-reload` next to the configuration. Include a fresh generation identifier and a SHA-256 digest of the validated bytes. A new generation matters even when the file returns to a previously signaled value.
- Keep the serialized JSON in memory. Compare the marker on valid calls. For a changed generation, read, verify and parse the selected file, then replace the cache and generation together. Serialize concurrent refreshes. The server never writes the marker.
- Keep the previous snapshot on failure. Report a tool error for a pending refresh that no longer matches the file. Silently serving stale preferences could select a provider that the user just disabled.

## Risks / Trade-offs

The command acknowledges the local signal, not every server. A lead that never calls the tool again keeps its previous result. Different paths to the same file can have different marker paths. For read-only directories, restart the client after editing the file.
