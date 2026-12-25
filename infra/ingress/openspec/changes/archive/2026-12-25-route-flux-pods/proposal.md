## Why

External Traefik can discover pod addresses but needs a route to each node's pod range.

## What Changes

Route both observed Flux node subnets through Router1. Guard forwarding before
the broad LAN accept rule and advertise the same destinations to the public
WireGuard peer. Limit access to the gateways and the Operator web port.

## Impact

Review and apply separately. No provider, credential, service or host changes
are part of this source-only review.
