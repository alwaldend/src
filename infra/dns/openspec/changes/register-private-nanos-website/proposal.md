## Why

Vault and DC1 clients must resolve the permanent website names to the local Nanos guest.

## What Changes

- Route the DC1 apex to the permanent guest and keep the `www` alias following it.
- Remove the temporary `nanos` record. Keep the public site routed to Yandex.

## Capabilities

### New Capabilities

- `private-nanos-website-dns`: private website provisioning prerequisite.

## Impact

Coordinate the DC1 cutover with the Download component's independent DC1 address record.
