---
title: Fallbacks
description: Set the order of model preferences and disable providers across roles.
---

Put the most suitable choice first. If it is unavailable or disallowed, the lead can consider the next eligible choice. Reading the catalog grants no permission to launch agents.

## Disable a provider

```toml title="synod.toml"
[providers.secondary]
enabled = false

[roles.review]
preferences = [
  { model = "secondary/reviewer", effort = "high" },
  { model = "primary/reasoner", effort = "xhigh" },
  { model = "local/reviewer" },
]
```

Synod filters `secondary` out of every role before returning the catalog. In this example the lead sees two choices for review.

1. Try `primary/reasoner` at `xhigh`.
2. If that pair is unavailable, consider `local/reviewer` with the client's default effort.

Remove the disabling setting and run `synod reload` to restore the previous order. Verify it with a fresh [tool call](../mcp/).

## Handle an empty list

If filtering leaves a role with no candidates, keep the work local when permitted or ask the user how to proceed. When the user explicitly requires an unavailable model, report the conflict before choosing a substitute.
