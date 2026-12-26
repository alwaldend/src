## Context

The public gateway already reaches the DC1 LAN over WireGuard. The only
Talos node retains its external load balancer exclusion label.

## Goals / Non-Goals

Give ingress its own address. Preserve public mTLS, backend TLS and Vault
login. Leave cluster provisioning and the API address unchanged.

## Decisions

Use the DC1 ingress record for the pool, Service request and gateway.
Install the privileged namespace, MetalLB with its CRDs, a restricted
single-address L2 pool, then Traefik. Only the single-node speaker
ignores the node exclusion. Disable peer discovery on the sole node.

## Risks / Trade-offs

Check address availability on the LAN before deployment. An allocated
address alone cannot establish that ARP and verified HTTPS work. The
single VM remains a failure point.
