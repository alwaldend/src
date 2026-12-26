## Context

The registry name is already part of Harbor's Vault login configuration.
The retired host and the registry share an address.

## Goals / Non-Goals

Plan one Talos control plane that also runs workloads. Keep the scope to
DNS and documentation. No public route, cluster or release is created.

## Decisions

Keep the existing registry address for service traffic. Use a separate
node A record and point the API CNAME at that node. Central Flux will
reconcile the Harbor chart through a remote HelmRelease.

## Risks / Trade-offs

The proposed node address is unused in the checked-in inventory. Verify
it on the LAN before provisioning. A single VM implies downtime during
node maintenance.
