## Why

Flux can install the existing Traefik and MetalLB mirrors directly.

## What Changes

Remove the host port wrapper's archive downloader and expose the existing
chart inventories and MetalLB layer 2 values to the workload root.

## Capabilities

### Modified Capabilities

- `third-party-flux-mirror` uses published Helm charts for ingress.

## Impact

The two third-party packages keep their versions, digests and publishers.
