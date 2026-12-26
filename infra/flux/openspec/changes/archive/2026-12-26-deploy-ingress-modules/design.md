## Context

The cluster has no VM. The API name already points to the reserved node
address. The Operator alias still resolves to public ingress in DC1.

## Goals / Non-Goals

Restore Flux and switch traffic after verifying the private HTTPS backend.

## Decisions

Use the owning Terraform roots and the public gateway's Traefik role.
Inspect the release and record bindings before removing temporary moves.
Use a temporary project-local read-only kubectl target to check readiness
with the workload identity and cluster CA. Remove it after verification.

## Risks / Trade-offs

Hold the DNS and gateway cutover if private TLS or the Operator is not
ready. Check full plans after cleanup.
