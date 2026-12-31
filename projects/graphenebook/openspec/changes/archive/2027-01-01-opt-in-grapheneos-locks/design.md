## Context

Platform and kernel locks each have a separate remote manifest.

## Goals / Non-Goals

Keep GrapheneOS sources out of routine builds. Keep documentation and
local development tools available.

## Decisions

Use Bazel's manual tag on both lock declarations. The existing image
rules already require explicit selection.

## Risks / Trade-offs

Wildcard test runs no longer check manifest freshness. Run the named
checks when updating the source selection.
