# Lead workflow trial

## Scope

The Codex app server discovered the read-only `synod_roles` tool and retrieved the [example catalog](../../../../ROADMAP.md#example-catalog) in an isolated Codex home. The payload matched the expected JSON. The client test used an ephemeral thread without a model turn.

The following is a manual lead exercise using the [standing instruction](../../../../ROADMAP.md#suggested-standing-instruction), that catalog and simulated availability. No workers ran. The exercise tests what decisions the instruction supports. It cannot establish how often a fresh agent will remember to call the tool unprompted.

| Source | Synthetic request or constraint | Lead decision |
| --- | --- | --- |
| Conversation | Add a feature including a small DTO mapping. | Consult the catalog once. Keep the mapping with the feature and avoid an extra handoff. |
| OpenSpec task | Decide a high-risk contract change, then review the resulting backend patch independently. | Retain the design decision. Reuse the catalog and choose `primary/reasoner` at `xhigh` for review. The disabled first choice is absent. |
| Conversation | The preferred reviewer is temporarily unavailable. | Choose `local/reviewer` when alternatives are allowed. |
| OpenSpec task | The user requires the unavailable reviewer. | Report the conflict. Do not silently substitute another model. |
| Conversation | The project forbids external execution. | Exclude external providers and use an allowed local option only if available. |
| OpenSpec task | All candidates have been filtered out. | Keep the task with the lead if permitted. Otherwise report the constraint. |

The manual exercise used the catalog for both sources. A role match alone did not justify splitting the mapping or outsourcing the high-risk decision. No provider access, billing route or production model identifier was verified.
