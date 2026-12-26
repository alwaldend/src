## Why

The LAN ingress VM still uses its old state address. Its 5122 MiB boot disk
is smaller than the previously declared capacity.

## What Changes

Match the existing disk size and migrate only the VM state and memory range.
Remove the temporary address mapping after the move.

## Impact

Defer all changes to routing, firewall rules, WireGuard and KMS.
