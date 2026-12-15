# ADR 0002 — Let users define roles and rank candidates

**Status** — Accepted for the design of Synod.

## Context

Users divide work differently. One may want a single reviewer while another needs separate backend and frontend reviewers. The same model can also draw on different subscriptions or use different reasoning effort depending on the task.

## Decision

Use a local TOML table per role, keyed by a user-chosen name. The lead interprets the name and optional description. Each role lists candidates in preference order. Each candidate names a `provider/model` and may specify `effort`. Changing the provider or effort creates a distinct choice, even when the underlying model is the same.

Synod validates the [configuration structure](../../README.md#example) without a built-in registry of roles, providers, models or effort levels. Providers are enabled unless explicitly disabled. Filtering preserves the relative order of the remaining entries.

The [lead](0001-lead-controls-execution.md) judges complexity and risk. Users who want separate preferences for routine and difficult work can define roles such as `coding-light` and `coding-complex`.

## Alternatives

A fixed list of task kinds with preferences for each difficulty and risk level would give users common labels. It would also require them to fit their own workflow into those categories and maintain combinations they may never use.

## Consequences

Users can move the file between clients and add roles or providers without a Synod release. Ambiguous names can lead to different interpretations across clients. A description can clarify the distinction.

Role names alone cannot establish that two users perform comparable work. Any future use of historical outcomes will also need to account for roles that change meaning over time.
