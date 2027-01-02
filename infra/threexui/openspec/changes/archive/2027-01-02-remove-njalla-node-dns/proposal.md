## Why

Retire the Njalla data-plane node and its public and DC1 DNS records.

## What Changes

Remove the node module, registration, Ansible host and both address records.
Update the architecture and subscription example to show yc1 alone.

## Capabilities

### Modified Capabilities

- `infra-threexui` retains only yc1 in the data plane.

## Impact

Clients using the hostname lose resolution after cache expiry. Other services
and other DNS names remain unchanged.
