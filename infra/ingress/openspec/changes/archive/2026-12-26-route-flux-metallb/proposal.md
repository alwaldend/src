## Why

The Flux cluster exposes HTTPS on a dedicated MetalLB address. Routing to
the node would bypass that Service and fail once the host port is removed.

## What Changes

Point the public gateway at the Flux ingress address from the DC1 DNS
inventory and retire the separate host port input.

## Capabilities

### Modified Capabilities

- `infra-ingress` routes verified HTTPS to the Flux LoadBalancer Service.

## Impact

The gateway package, offline route test and deployment notes change.
WireGuard already routes the DC1 LAN.
