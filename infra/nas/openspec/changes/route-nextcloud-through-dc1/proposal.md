## Why

The LAN alias for Nextcloud resolves to the TrueNAS management interface,
whose certificate does not cover `cloud.alwaldend.com`.

## What Changes

- Point the DC1 `cloud` alias at the DC1 Traefik instance once its route is deployed.

## Capabilities

### Modified Capabilities

- `infra-nas`: Route the DC1 Nextcloud name through local ingress.

## Impact

The NAS DNS root manages the alias. The existing public alias and the NAS
upstream records retain their destinations.
