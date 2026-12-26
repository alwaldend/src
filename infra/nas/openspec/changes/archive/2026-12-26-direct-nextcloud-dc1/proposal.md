## Why

Nextcloud can serve local HTTPS independently of the ingress VM and Kubernetes.

## What Changes

Publish the app on its own TrueNAS address. Preserve the management endpoint,
the canonical URL and the public client certificate requirement.

## Capabilities

### Modified Capabilities

- `truenas-services` manages the LAN binding and app network settings.
- `infra-nas` directs DC1 clients straight to Nextcloud.

## Impact

Adopt the existing interface without replacing it. The cutover requires a
reviewed network change and a coordinated public backend update.
