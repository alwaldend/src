## Why

Every managed cluster needs a distinct Flux identity alongside its own administrator authentication.

## What Changes

- Enable scoped JWT authentication by default on control planes with a flux_disabled opt-out. Reuse common API authentication and firewall configuration.

## Capabilities

### New Capabilities

### Modified Capabilities

- `project-tf-modules` – Enable scoped JWT authentication by default on control planes with a flux_disabled opt-out. Reuse common API authentication and firewall configuration.

## Impact

Talos configuration generation, Vault public issuer lookup and offline tests.
