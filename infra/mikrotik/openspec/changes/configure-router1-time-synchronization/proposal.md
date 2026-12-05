## Why

Router1 responds to LAN NTP queries but initially reported an unsynchronized clock. The router and its LAN clients need an upstream time reference.

## What Changes

- Manage Router1's NTP client and server in a dedicated Terraform root.

## Capabilities

### Modified Capabilities

- `infra-mikrotik` gains declarative Router1 time synchronization.

## Impact

Router1 NTP, with an independent Terraform state and the existing RouterOS credential.
