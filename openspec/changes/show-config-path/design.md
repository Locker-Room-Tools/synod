# Print the configuration path

## Context

The server and reload command already share flag handling and home directory lookup.

## Goals / Non-Goals

Print one absolute path for the current invocation. No editor, file creation or inspection of other sessions.

## Decisions

Dispatch `config path` through the same parser. Resolve relative paths using the working directory. Do not start the server or read TOML.

## Risks / Trade-offs

A separately configured client may use another working directory or override. Pass the same path and working directory to reproduce that selection.
