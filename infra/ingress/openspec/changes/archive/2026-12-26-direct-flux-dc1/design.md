## Context

Public Traefik already targets the MetalLB address with verified HTTPS.

## Goals / Non-Goals

Separate the two browser paths while keeping the public proxy unchanged.

## Decisions

Check that the public route and private DNS refer to the same backend
and that the Operator TLS name remains constant.

## Risks / Trade-offs

The public gateway cannot enforce its client authentication on DC1 traffic.
Cluster Traefik still serves HTTPS and the Operator still requires Vault.
