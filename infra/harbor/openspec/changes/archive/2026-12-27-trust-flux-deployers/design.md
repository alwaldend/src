## Context

Harbor needs to recognize the Flux deployer independently of its Vault administrators.

## Goals / Non-Goals

Use default Flux trust and grant the Harbor setup identity read access to a dedicated public issuer record. Defer workload permissions and Git reconciliation.

## Decisions

Grant read on the exact public KV path and use the Talos module defaults for authentication. Keep the existing Vault administrator binding.

## Risks / Trade-offs

Configure Flux discovery before consumers. After a Flux CA change, refresh
managed cluster configuration. Roll back receiving trust before removing discovery.
