## Context

Harbor needs the same Talos NoCloud template as Flux.

## Goals / Non-Goals

Enable provisioning under Harbor's identity without changing other grants.

## Decisions

Assign the existing template, local storage and wired network by name in
the DC1 pool. Use the existing exact OIDC subject mapping.

## Risks / Trade-offs

Verify the synchronized subject and review the shared plan before applying
the grant.
