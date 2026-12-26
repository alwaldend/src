## Why

Traefik can use a dedicated LAN address without claims on host ports or
an exception to normal pod security.

## What Changes

Declare a private ingress A record, install MetalLB in native layer 2 mode
and expose a regular Traefik Deployment through a LoadBalancer Service.

## Capabilities

### Modified Capabilities

- `infra-flux` moves the network exception to MetalLB and the HTTPS address to DNS.

## Impact

The DNS and workload roots, diagrams and gateway backend change. The
control plane stays on its current IP. Deployment is separate.
