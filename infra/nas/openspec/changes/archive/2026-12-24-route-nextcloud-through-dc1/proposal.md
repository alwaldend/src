## Why

The LAN alias should follow ingress host changes automatically.

## What Changes

- Point the DC1 `cloud` alias at the shared ingress name once its route is deployed.

## Capabilities

### Modified Capabilities

- `infra-nas`: Route the DC1 Nextcloud name through local ingress.

## Impact

The NAS DNS root manages the alias. The existing public alias and the NAS
upstream records retain their destinations.
