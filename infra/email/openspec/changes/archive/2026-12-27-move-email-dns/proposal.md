## Why

Mail routing and authentication need a component with its own DNS
declaration, Vault identity and state.

## What Changes

- Move the mail records to Email and use the standard DNS root.
- Declare a DNS-only AppRole in a separate administrative Terraform root.

## Capabilities

### New Capabilities

- `email-dns` owns the mail records, DNS state and role configuration.

## Impact

Provisioning the role and transferring existing mail bindings require
separate authorization before normal DNS operations.
