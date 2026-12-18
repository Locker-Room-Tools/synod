---
title: MCP tools
description: Call the read-only synod_roles tool and interpret default and compact responses.
---

Synod exposes one read-only tool over stdio. The lead can read it once per session and reuse the preferences until a reload or restart. The request needs no source code, task prompts or provider credentials.

## Call synod_roles

Send an empty object as the tool arguments. A review role with one eligible candidate looks like this in the default JSON response.

```json
{
  "roles": [
    {
      "name": "review",
      "preferences": [{ "model": "local/reviewer" }]
    }
  ]
}
```

The lead matches a role by name and optional description. It checks user instructions, permissions and model availability before acting on the [ordered preferences](../fallbacks/).

## Compact responses

Add `--compact` to the server arguments and restart the connection only when the client can decode all three forms. The request stays the same. Check the response format after every reload.

- Without `role_fields`, read the usual objects.
- With `role_fields`, read each role as a row. Decode inline preference rows with `preference_fields`.
- With `choices`, follow each role's `choice_indices` in order. Each zero-based index points into this response's `choices` table.

```json
{
  "role_fields": ["name", "choice_indices"],
  "preference_fields": ["model", "effort"],
  "choices": [["team/solver", "high"], ["local/b"]],
  "roles": [["build", [0, 1]], ["review", [1, 0]]]
}
```

Here `build` starts with `team/solver` at high effort. Review starts with `local/b`. A missing trailing effort stays unspecified. Remove the flag and restart to restore the default format.
