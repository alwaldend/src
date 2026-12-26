## Context

Ansible binaries use rules_pkg destinations as runfile paths. Role inputs
include renamed executables, and the lock extension already adds a runtime prefix.

## Goals / Non-Goals

Support reuse across collections without requiring an archive or installation.

## Decisions

Use separate source and runtime mappings. Preserve mapped inputs directly
so consumers can assemble multiple collections without copying binary assets.
Apply the search prefix to local sources once and merge prefixed dependencies.

## Risks / Trade-offs

A misplaced prefix can silently hide a collection. Exercise both mappings
and query the pinned Galaxy CLI in an isolated test.
