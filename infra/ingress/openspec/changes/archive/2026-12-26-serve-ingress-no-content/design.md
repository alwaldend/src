## Context

Public services inherit mandatory client authentication from Traefik.

## Goals / Non-Goals

Provide a gateway probe independent of backend health. Leave LAN ingress alone.

## Decisions

Match the hostname on every path. Inherit default mTLS and use the existing
HTTP challenge resolver.
Keep the response inside Traefik to avoid a new service dependency.

## Risks / Trade-offs

Monitors need a trusted client certificate and must accept HTTP 418.
