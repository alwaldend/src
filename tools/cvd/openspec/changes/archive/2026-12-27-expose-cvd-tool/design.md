## Context

The pinned executable already preserves the name required for command dispatch.

## Goals / Non-Goals

Share the existing client without adding dependencies or installing host services.

## Decisions

Point the tools alias at the third-party executable and the GrapheneBook
alias at the tools target.

## Risks / Trade-offs

Check both labels to catch visibility or command dispatch regressions.
