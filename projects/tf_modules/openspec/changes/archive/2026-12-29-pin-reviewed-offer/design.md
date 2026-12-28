## Context

Terraform records data source results in the plan. A second marketplace search during apply may select a different offer.

## Goals / Non-Goals

Preserve the reviewed selection and keep contract maintenance independent of available capacity. Keep existing callers strict by default.

## Decisions

Use the shared offer data source and an explicit flag for an empty result. The instance resource enforces a valid selection for new and replacement rentals.

## Risks / Trade-offs

The marketplace is read during ordinary planning. An unavailable API can still block a plan.
