## Context

The three roles share files, with a single writer per draft and independent validation.

## Goals / Non-Goals

Keep the translator sequential. Improve observability and allow concurrent reading. Keep existing approval, checkpoint and storage checks.

## Decisions

Choose the earliest actionable range on each general reviewer request. Keep approval in order and wait inside the command when caught up. Include terminology from the relevant context and use existing local state for validation comparisons. Time each new range locally, excluding fix-only updates, and keep batch elapsed time separate.

## Risks / Trade-offs

Observed drafting speed includes translator work between calls. Missing timing or a restart must never block draft recovery or grant approval.
