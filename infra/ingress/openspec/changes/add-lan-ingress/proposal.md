## Why

DC1 services have individual reverse proxies. A shared LAN instance gives
future LAN routes a dedicated entry point.

## What Changes

- Provision a DC1 virtual machine for an independent Traefik instance.
- Publish a private DNS name and serve a Vault-issued HTTPS health endpoint.
- Declare the Vault and Xen Orchestra access required for rollout.
- Serve Nextcloud through DC1 ingress with Vault-issued HTTPS.

## Capabilities

### New Capabilities

- LAN ingress (`lan-ingress`) provides a shared reverse proxy endpoint for DC1.

## Impact

Ingress, Vault, and Xen Orchestra infrastructure declarations. The NAS owner
controls the Nextcloud DNS cutover.
