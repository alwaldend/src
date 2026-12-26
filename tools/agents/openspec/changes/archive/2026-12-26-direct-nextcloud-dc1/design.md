## Context

The public gateway is the only remaining ingress machine.

## Decisions

Point the existing diagnostic command and evaluation at the inventory host.
Keep the same project identity, host CA verification and read-only checks.

## Risks

A stale hostname would direct diagnostics to a retired machine.
