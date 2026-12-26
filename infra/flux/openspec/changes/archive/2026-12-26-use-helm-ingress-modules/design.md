## Context

Traefik needs the layer 2 pool before Helm can wait for an address.

## Goals / Non-Goals

Keep the single-node deployment and existing TLS and DNS behavior.

## Decisions

Pass inventory pins and the DNS address from Flux. Order Traefik after
MetalLB and the Operator ingress after Traefik. Move existing state
bindings within the same root.

## Risks / Trade-offs

Check for release replacement before deployment. Compare the rendered
resources with the previous revision.
