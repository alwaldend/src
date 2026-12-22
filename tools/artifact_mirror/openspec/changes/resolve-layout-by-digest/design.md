## Context

The inventory already supplies the manifest digest.

## Decisions

Use the same ORAS digest reference for preflight and copy. Keep staged upstream images addressed by tag.

## Risks / Trade-offs

A layout can contain multiple manifests. The inventory selects exactly one.
