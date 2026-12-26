## Context

Both forges share candidate checks. Only one forge applies to a given destination.

## Goals / Non-Goals

Keep common gates visible while loading only relevant instructions. No change
to publication authority, sandbox permissions or cache lifetime.

## Decisions

Put provider-specific actions in linked references. For repeated OpenSpec work
use a task-local Bazel launcher with the owner selected at execution. Keep
one-shot commands available. Use the wrapper's summary for bounded discovery.

## Risks / Trade-offs

A stale launcher can execute old code. Refresh it after changes to its inputs
or workspace. Never reuse a prior approval as permission for another action.
