## Context

The public gateway already reaches the Flux node's LAN through WireGuard.
Flux owns the node address, Operator hostname and HTTPS NodePort.

## Goals / Non-Goals

Keep the verified TLS backend and client certificate requirement. Leave
direct access to the Operator pod disabled.

## Decisions

Read the control-plane address from Flux DNS and retain the shared
NodePort setting. Keep only the control-plane subnet in the map consumed
by RouterOS and WireGuard. Share the gateway inventory with Flux setup
so the API firewall uses the existing peer address.

## Risks / Trade-offs

The only node has no failover during a reboot. Confirm the pod subnet
and backend encryption before any future pod routing cutover.
