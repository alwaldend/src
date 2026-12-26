## Context

The public gateway already reaches the DC1 LAN through WireGuard.

## Goals / Non-Goals

Use the cluster Service address while preserving client authentication,
backend certificate verification and the existing pod routing plan.

## Decisions

Read the dedicated ingress address and the Operator TLS name from the same
Flux DNS inventory. Target port 443, as for the other HTTPS LAN backends.

## Risks / Trade-offs

The Service address must be advertised and reachable from the gateway
before switching the route. An offline render cannot verify reachability.
