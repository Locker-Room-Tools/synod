# Refresh the role catalog

## 1. Signal and apply a refresh

- [x] 1.1 Share path selection and validation with the reload command. Check valid overrides and failed validation without changing the existing signal.
- [x] 1.2 Publish a fresh generation atomically and refresh the cached JSON when a valid call observes a new generation. Test intervening edits, repeated content and error recovery.
- [x] 1.3 Document cache lifetime and the writable directory requirement. Exercise the CLI with multiple processes, verify independent paths and run the race detector.
