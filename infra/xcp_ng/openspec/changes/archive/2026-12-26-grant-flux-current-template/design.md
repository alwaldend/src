## Context

The resource sets depend on all AppRole storage lookups. Even a targeted
Flux plan included pending creates for three accounts.

## Goals / Non-Goals

Grant access to the current Talos template without changing other accounts.

## Decisions

Use a temporary opt-in filter for the three unprovisioned accounts. Inspect
the full staged plan and apply only the Flux resource set if other changes
remain. Remove the selector and recheck the full unfiltered plan.

## Risks / Trade-offs

Filtering provisioned accounts could revoke access. Require zero removals
and confirm the exact old and new template IDs before proceeding.
