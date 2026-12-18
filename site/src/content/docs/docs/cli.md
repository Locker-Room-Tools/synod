---
title: CLI commands
description: Inspect configuration paths, refresh running servers and manage installed Synod releases.
---

These examples assume `synod` is on your `PATH`. Otherwise use the [full executable path](../installation/).

| Command | Result |
| --- | --- |
| `synod` | Start the MCP server over standard input and output. |
| `synod --compact` | Allow a smaller response for [compatible clients](../mcp/#compact-responses). |
| `synod config path` | Print the absolute path to the selected catalog. |
| `synod reload` | Validate the file and signal running servers. |
| `synod version` | Print the build version without opening the catalog. |
| `synod update` | Check for a newer stable release and update a managed installation. |
| `synod cleanup` | Remove verified inactive backups, including the rollback copy. |

## Work with a separate catalog

```sh
synod config path --config ./team.toml
synod reload --config ./team.toml
```

Use the same path the client passed to the server. Each successful reload replaces a small `.synod-reload` marker beside the catalog. If you edit the file again, repeat the reload.

## Retain a rollback copy

At startup a managed stable release keeps the newest verified backup below its own version and attempts to remove older copies. Run `synod cleanup` only when you no longer need the rollback copy.
