## Context

A direct Git checkout uses the host Git client and bypasses the archive cache.

## Goals / Non-Goals

Explain the preferred source workflow while preserving approval requirements.

## Decisions

Prefer native locks and checksummed downloads. Distinguish lazy repository
fetches from cache reuse when explaining the choice.

## Risks / Trade-offs

Git-based manifest clients remain appropriate when they own source selection.
