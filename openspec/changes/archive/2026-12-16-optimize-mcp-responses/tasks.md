# Optimize MCP responses

See the [evaluation](evaluation.md) for the frozen baseline, selection rule, paired lead trial and limitations.

## 1. Establish the baseline

- [x] 1.1 Capture v1 `tools/list` and `tools/call` results in an offline harness. Record tokenizer, fixture versions, prompts and counting rules. Check that the catalog is sent once.
- [x] 1.2 Reproduce the design fixtures. Add empty, sparse, Unicode, mixed-effort, duplicate, reordered and disabled-provider cases. Compare all three encodings including headers and tables.
- [x] 1.3 Choose and document a deterministic estimator, selection margin and tool description budget. Check their estimates against measured tokens on held-out catalogs, especially small ones.

## 2. Implement opt-in encoding

- [x] 2.1 Preserve existing startup behavior and the empty tool input. Add the proposed server opt-in and concise decoding instructions only for that mode.
- [x] 2.2 Encode inline and indexed rows from the same filtered snapshot. Prove exact round trips with an independent test decoder, including missing effort, empty descriptions, duplicate positions and empty lists.
- [x] 2.3 Select the encoding at snapshot construction. Test deterministic fallback, repeated calls, changes of format on reload, invalid refreshes and isolation between processes.

## 3. Verify the lead workflow before shipping

- [x] 3.1 Run the default and opt-in contracts over stdio. Assert one read-only tool, one complete text payload, no duplicate structured payload and no format parameter in the input schema.
- [x] 3.2 Compare the same lead tasks under v1 and adaptive mode. Score exact role, model, effort, fallback order and decisions to avoid delegation. Report results per scenario group.
- [x] 3.3 Count tool definitions and decoding instructions once per session plus model-visible calls, responses and retries. Require lower aggregate cost and no selection accuracy regression in any group. Record the evidence or keep v1 alone.
- [x] 3.4 Document the accepted formats, examples and how to return to v1. Validate the OpenSpec change and run the existing catalog and reload suites.
