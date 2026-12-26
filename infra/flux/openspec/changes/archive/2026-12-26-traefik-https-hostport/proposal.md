## Why

The public gateway can reach the single Flux node over WireGuard.
Use standard HTTPS on the node without running Traefik as root.

## What Changes

Expose TCP 443 through the CNI, keep the Service internal and scope the
Pod Security exception to the infrastructure-owned Traefik namespace.

## Capabilities

### Modified Capabilities

- `infra-flux` serves HTTPS on the single control plane through a host port.

## Impact

The gateway consumes the new port from the shared Flux inventory.
Single-node updates briefly interrupt HTTPS.
