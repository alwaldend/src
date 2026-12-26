## Why

The Nanos website needs an isolated ACME enrollment role.

## What Changes

- Allow the website AppRole to request EAB for a role scoped to `alwaldend.com` and `www.alwaldend.com`.

## Capabilities

### New Capabilities

- `nanos-website-enrollment`: private website provisioning prerequisite.

## Impact

The dedicated Vault role serves the local website's ACME client.
