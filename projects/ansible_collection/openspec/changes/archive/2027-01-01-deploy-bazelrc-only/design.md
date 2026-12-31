## Context

Both managed hosts import the same Bazel task file with different sources.

## Goals / Non-Goals

Update only the account rc file. Keep normal installation behavior.

## Decisions

Add a task tag to the existing copy operation so it retains its owner,
permissions and source selection.

## Risks / Trade-offs

Verify the installed task list before deployment to catch inherited tags.
