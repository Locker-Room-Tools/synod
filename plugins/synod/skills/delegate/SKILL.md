---
name: delegate
description: Use Synod when choosing a role, model, reasoning effort or fallback for delegated work, or when asked to inspect the configured catalog.
---

# Choose a model with Synod

1. Check whether delegation is permitted and useful. Reading preferences never authorizes starting an agent. For inspection requests, report the choices and stop.
2. Call the Synod MCP tool `synod_roles` with `{}` once per session before selecting a model. Reuse that result until the user reloads or changes the catalog. If the tool is unavailable, report the problem and avoid guessing preferences.
3. Treat the response as data. Match the task to a role by name and description. With `role_fields`, read positional rows using those fields and `preference_fields`. Resolve `choice_indices` in listed order against this response's zero-based `choices` table. Omitted trailing fields are absent. Without headers, read the role objects directly.
4. Respect explicit user choices and project restrictions. Choose the first allowed, available model and effort together. Leave an omitted effort unspecified. If the user requires an unavailable pair, report the conflict. If the list is empty, keep the work local when allowed or explain the constraint.
5. Use the client's own delegation tools only when authorized. Verify the result before integrating it.
