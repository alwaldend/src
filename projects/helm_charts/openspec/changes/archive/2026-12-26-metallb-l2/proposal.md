## Why

Ingress needs a LAN address that other clusters can provision without
granting their application pods access to a node port.

## What Changes

Replace the Traefik host port wrapper with a reusable chart for a dedicated
MetalLB pool and layer 2 advertisement. Keep the privileged namespace
chart available for the MetalLB speaker.

## Capabilities

### Modified Capabilities

- `helm-charts` provides opt-in MetalLB address pools for named namespaces.

## Impact

The shared chart package, offline tests and usage examples change. Cluster
owners supply the MetalLB installation and reserved addresses.
