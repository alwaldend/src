## Context

The provider receives a query from the shared Terraform module.

## Goals / Non-Goals

Exercise the default across rental modes without allocating resources.

## Decisions

Check the submitted request in the existing fixture.

## Risks / Trade-offs

The offline fixture cannot establish future marketplace capacity.

## Verification

The loopback offer fixture rejected the 12.9 query. With the new default, the full Terraform acceptance suite passed. Keeping the assertion at the HTTP boundary covers both rental modes and avoids a second provider fixture.
