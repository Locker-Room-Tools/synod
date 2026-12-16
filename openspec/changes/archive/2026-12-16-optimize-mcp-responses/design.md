## Context

The [role catalog](../../../specs/role-catalog/spec.md) is a complete, ordered set of user preferences. The [lead agent](../../../../docs/adr/0001-lead-controls-execution.md) needs all fallback choices in the same call. Two roles can use the same candidates in opposite orders. Sharing a candidate is safe when both its model and its optional effort match exactly.

## Goals / Non-Goals

Reduce the cost of reading a catalog without changing the lead's decision. Keep one offline tool, one response and no dependency on earlier calls. Defer shared preference lists, independent effort tables, cross-call handles, paging, sampling and model-specific ranking. Leave the first release unchanged.

## Decisions

### Compatibility

Use the server startup flag `--compact` for compatible clients. Existing launch commands keep the v1 JSON and tool description. The client still sends `{}`. Only the opt-in server needs a short description of the possible encodings. Restart without the flag to return to v1. A reload changes the catalog within the existing mode.

The absence of `role_fields` identifies v1. When present, it describes positional role rows. A `choices` table distinguishes indexed rows from inline rows. Each result carries all information required to decode it.

### Equivalent examples

The examples use whitespace for readability. Actual payloads use compact JSON.

**V1 objects**

```json
{
  "roles": [
    {"name":"build","preferences":[{"model":"team/solver","effort":"high"},{"model":"local/b"}]},
    {"name":"review","description":"Check changes","preferences":[{"model":"local/b"},{"model":"team/solver","effort":"high"}]},
    {"name":"test","preferences":[]}
  ]
}
```

**Inline rows**

```json
{
  "role_fields":["name","preferences","description"],
  "preference_fields":["model","effort"],
  "roles":[
    ["build",[["team/solver","high"],["local/b"]]],
    ["review",[["local/b"],["team/solver","high"]],"Check changes"],
    ["test",[]]
  ]
}
```

**Indexed rows**

```json
{
  "role_fields":["name","choice_indices","description"],
  "preference_fields":["model","effort"],
  "choices":[["team/solver","high"],["local/b"]],
  "roles":[
    ["build",[0,1]],
    ["review",[1,0],"Check changes"],
    ["test",[]]
  ]
}
```

### Selection and caching

Build candidates from one validated, filtered catalog. Keep the existing deterministic role order. Assign zero-based indices at first use. Drop a trailing optional column from its header if no row uses it. Omit a missing trailing value in an individual row. An explicitly empty description remains an empty string. Every role retains a preference array, including empty arrays.

Evaluate once during initial snapshot construction and once per accepted refresh. Compare complete serialized candidates including headers and tables. Estimate one token per four UTF-8 bytes without rounding. Prefer inline rows over indexed rows on a tie. Keep v1 unless the winning row format saves more than 64 bytes. The [evaluation](evaluation.md) records the margin, instruction costs and limits of this estimate. No tokenizer ships with the server.

Keep the chosen text with the snapshot. A successful reload replaces text and references together. A failed refresh follows the [reload contract](../2026-12-16-reload-role-catalog/specs/role-catalog/spec.md). An index never identifies a model outside its own response.

## Evidence and trade-offs

The [Synapse tool format](https://github.com/Locker-Room-Tools/synapse/blob/99a123c2e5140d0a485561ecb0b9ba2f325f803b/docs/tools.md#L116-L131) motivated the comparison. These are exploratory Synod measurements using `o200k_base` on minified tool text. They exclude instructions and follow-up calls.

| Catalog | V1 | Inline | Indexed pairs | Shared lists |
| --- | ---: | ---: | ---: | ---: |
| One role, one preference | 18 | 27 | 32 | 34 |
| Repository example, six roles | 192 | 153 | 158 | 170 |
| Six roles with the same three choices | 297 | 227 | 151 | 129 |
| Six roles with all six permutations of those choices | 297 | 227 | 151 | 244 |

The repeated fixtures keep the example role names and descriptions. The three choices are `primary/reasoner` at `xhigh`, `local/reviewer` at `high` and `primary/researcher` without effort. Shared lists lose most of their advantage when priority changes. The separate model and effort tables in the [earlier measurements](../../../../ROADMAP.md#compact-response-experiments) add another lookup for the lead.

## Risks / Trade-offs

A shorter payload can require more instructions or trigger another call. Measure the actual combined description for adaptive mode, the tool schema, returned text and follow-ups for the same tasks. Report payload and total cost separately. Keep identical prompts, availability constraints, models and trial counts across comparisons. Count an incorrect effort or fallback as an incorrect selection. Include empty lists and cases where the lead must decline to delegate.

Require exact round trips on every fixture, lower aggregate context use and no drop in correct selections per scenario group before shipping opt-in support. If the experiment fails, retain v1. No provider calls, telemetry or persistent user history are part of Synod's runtime.
