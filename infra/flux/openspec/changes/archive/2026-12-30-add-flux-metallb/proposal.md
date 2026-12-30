## Why

Flux can reconcile platform services. Its single node needs a Layer 2 load balancer for the reserved ingress address.

## What Changes

Register MetalLB and its dependent pool through platform sync. Allow the only control plane to advertise the ingress IP and disable peer discovery.

## Capabilities

### Modified Capabilities

- `infra-flux` gains a cluster-local MetalLB installation and an explicit ingress address pool.

## Impact

Merging activates both reconciliations. Keep Terraform bootstrap, DNS, routers, ingress workloads and remote clusters unchanged. Verify the two builds, their dependency and the reserved address offline.
