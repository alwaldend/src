## Context

Harbor needs to authenticate a dedicated deployment identity issued by the Flux cluster.

## Goals / Non-Goals

Publish the public issuer details separately from administrator access. Allow registered nodes to discover signing keys. Enable object identity for helm-controller and create a local account with no workload permissions. Defer workload permissions and Git reconciliation.

## Decisions

Use the built-in issuer discovery role for anonymous GETs behind the API firewall. Share the target inventory between the firewall and Helm. Publish a separate KV entry so clients can verify TLS without reading the Talos credentials.

## Risks / Trade-offs

Configure Flux discovery before consumers. After a Flux CA change, refresh
managed cluster configuration. Roll back receiving trust before removing discovery.
