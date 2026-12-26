## Why

The Traefik namespace is a workload prerequisite shared with other clusters.
Talos bootstrap only creates missing objects.

## What Changes

Install the shared namespace chart before Traefik and remove the bootstrap
manifest. Preserve the existing Traefik release and its admission policy.

## Capabilities

### Modified Capabilities

- `infra-flux` assigns the namespace to the workload root.

## Impact

Both Flux Terraform roots and their offline tests change. Existing namespaces
without Helm ownership require separate migration before deployment.
