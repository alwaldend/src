## Context

The third-party Helm mirror and Images publisher already have separate
owners. Flux can use Forgejo as a chart source once a sync is configured.

## Goals / Non-Goals

Provide a pinned MetalLB Helm package for L2 without selecting a cluster,
assigning LAN addresses or changing the bootstrap order.

## Decisions

Use the upstream release archive unchanged. Verify its digest against the
publisher's Helm index and check that native mode renders only the two
workloads covered by the Images inventory.

## Risks / Trade-offs

Chart defaults can enable additional routing components. Render the L2
values on each upgrade and check every container reference before publication.
