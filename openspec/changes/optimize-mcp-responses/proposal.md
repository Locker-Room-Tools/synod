## Why

Synod returns a complete catalog in one call. Repeating field names and the same model and effort across roles costs context, especially when users assign similar fallback lists in different orders. Small catalogs can cost more to decode when a response adds headers or lookup tables.

This proposal targets work after the first stable release. It does not change the first release or require a release to adopt a new response format.

## What Changes

- Preserve the current JSON response by default. Allow an operator to opt a server into adaptive encoding without adding tools or changing the empty request.
- Compare ordinary JSON, positional rows and rows referencing a response-local table of exact model and effort pairs. Cache one complete representation per catalog snapshot.
- Measure end-to-end context cost and the lead's ability to select the right model, effort and fallback before enabling compact output for users.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `role-catalog` — Define compatible, lossless encodings for the read-only `synod_roles` result.

## Impact

Future work affects server startup, serialization, snapshot refresh, tool descriptions, client examples and tests. Existing TOML files, provider exclusions, explicit reload semantics and the lead's responsibility for execution stay unchanged. No release workflow changes are needed.
