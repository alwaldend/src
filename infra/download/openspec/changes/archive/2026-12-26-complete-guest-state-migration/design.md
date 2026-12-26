## Context

The module owns the guest. The address transition has a limited lifetime.

## Goals / Non-Goals

Remove completed transitions without changing unrelated infrastructure.

## Decisions

Check the owning backend before removal and repeat the full plan afterward.

## Risks / Trade-offs

Removing a move too early can cause replacement. Preserve any pending move.
