---
title: Roles and models
description: Define role names, descriptions, model IDs and reasoning efforts in synod.toml.
---

Synod reads one TOML file. The default is `~/.config/synod/synod.toml`. Run `synod config path` to print the full path, even if the file does not exist yet.

## Define the work

Give each role a name and a required `preferences` list. A short `description` helps the lead distinguish similar tasks. Quote names containing dots or spaces.

```toml title="synod.toml"
[roles.implementation]
description = "Implement a scoped change."
preferences = [
  { model = "primary/reasoner", effort = "medium" },
]

[roles.testing]
description = "Exercise the edge cases."
preferences = [
  { model = "local/tester" },
]
```

Use exact `provider/model` identifiers from your client. Set `effort` only when the model supports the requested value. Synod stores preferences locally. Your lead checks model availability and permissions.

The [example catalog](https://github.com/Locker-Room-Tools/synod/blob/main/synod.example.toml) includes research, analysis, architecture, implementation, review and testing. You can also [build a catalog with your agent](https://github.com/Locker-Room-Tools/synod/blob/main/docs/setup.md).

## Apply changes

```sh
synod reload
```

A successful reload signals connected servers to refresh on their next call. Ask the lead to read `synod_roles` again. If validation fails, fix the error and retry. The previous catalog stays active.

For a separate catalog, start the server with `--config /absolute/path/to/team.toml` and pass the same argument to `synod reload`. Relative paths depend on the client's working directory.
