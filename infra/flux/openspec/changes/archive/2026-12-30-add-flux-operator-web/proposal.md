## Why

Flux has a working Vault issuer and refreshed OIDC credentials. The Operator still starts an unauthenticated web server, so the reserved hostname cannot yet serve the dashboard.

## What Changes

- Configure the bootstrap Operator to watch the web Secret and trust the server CA.
- Reconcile the TLS route and read-only viewer permissions from Git. Keep unconfigured pods out of the route during upgrades.

## Capabilities

### Modified Capabilities

- `infra-flux` exposes the dashboard through the existing DC1 and public gateways with Vault login.

## Impact

The Flux workload root updates the Operator Deployment. Platform sync owns the application route, certificate and access bindings. Existing Gateway, DNS and Vault infrastructure stays in place.
