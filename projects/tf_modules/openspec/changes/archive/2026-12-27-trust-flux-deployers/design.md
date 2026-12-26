## Context

Every managed cluster needs a distinct Flux identity alongside its own administrator authentication.

## Goals / Non-Goals

Enable scoped JWT authentication by default on control planes with a flux_disabled opt-out. Reuse common API authentication and firewall configuration. Defer workload permissions and Git reconciliation.

## Decisions

Resolve the public Flux endpoint, address and CA from one KV object. Combine the Vault and Flux authenticators in one Talos document and derive the audience and service account subject from the cluster name.

## Risks / Trade-offs

Configure Flux discovery before consumers. After a Flux CA change, refresh
managed cluster configuration. Roll back receiving trust before removing discovery.
