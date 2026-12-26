## Context

The pool is opt-in. Traefik requests its own IP. Only MetalLB needs a
privileged namespace.

## Goals / Non-Goals

Support a single control plane or multiple speakers with the same modules.

## Decisions

Keep the module dependencies independent. The caller sequences
installation and supplies the address and eligible namespaces. Enable
speaker gossip and respect exclusion labels by default.
Expose the pool and requested Service binding so callers can verify that
the address and namespace agree across modules.

## Risks / Trade-offs

Test single-node overrides and ordinary cluster defaults separately.
Keep the Helm release names and compare packaged templates offline.
