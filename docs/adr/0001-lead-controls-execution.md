# ADR 0001 — Keep execution with the lead agent

**Status** — Accepted for the design of Synod.

## Context

The lead already has the request, project rules and tools for running agents. A handoff can cost more time and quota than it saves once the lead transfers context and checks the result. Provider APIs and CLI flags also change independently of the user's preferences.

## Decision

Synod will expose the [role catalog](0002-user-defined-roles.md) through one read-only MCP tool, `synod_roles`. It will read local configuration and filter explicitly disabled providers. A listed candidate expresses a preference. Availability depends on the lead's current session.

The lead decides whether to delegate, selects a role, checks access, launches and monitors workers, handles failures and verifies results. Explicit user requirements, project restrictions and disabled providers take precedence over preferences. If a required model is unavailable, the lead should report the conflict. It may keep work local when allowed.

The user or client chooses the initial lead before Synod enters the workflow.

## Alternatives

We considered having Synod launch external CLI workers while the lead managed native subagents. This would split supervision across two systems and require Synod to track each provider's invocation and error handling conventions.

## Consequences

Synod can operate without provider credentials, task prompts, source files or worker processes. Changes to a provider's launch command can be handled where the lead invokes it.

Synod cannot guarantee that a lead consults the catalog, follows its order or uses a particular account. The [v1 workflow trial](../../ROADMAP.md#4-verify-the-lead-workflow) will test how reliably a standing instruction guides the lead.
