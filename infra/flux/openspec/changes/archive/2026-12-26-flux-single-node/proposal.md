## Why

Flux needs a schedulable cluster again. A single Talos VM can host the
control plane and the Flux workloads at the existing API address.

## What Changes

- Provision one node through the shared Talos module with a dedicated setup backend.
- Restore the private API policy, Vault authentication, registry trust and administrator binding.
- Remove the retired worker from DNS and workload placement. Keep verified HTTPS through public ingress.

## Capabilities

### Modified Capabilities

- `infra-flux` gains single-node provisioning and co-located Traefik.

## Impact

The Flux project owns cluster provisioning. Its existing AppRole, DNS
and workload states stay separate. No live operations are included.
