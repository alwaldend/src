## Context

The discovery target generates links to canonical skill directories.

## Goals / Non-Goals

Disable discovery and remove instructions to load the skill. Preserve its
implementation and the operational Blender workflow.

## Decisions

Remove the registration and regenerate links. This keeps the change reversible
without introducing a second discovery mechanism.

## Risks / Trade-offs

Existing sessions may retain the prior skill list until they reload it.
