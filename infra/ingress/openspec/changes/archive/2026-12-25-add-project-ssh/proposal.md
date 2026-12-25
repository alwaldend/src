## Why

Ingress diagnostics should use the same credentials as project automation.

## What Changes

Expose the ingress AppRole and its Ansible SSH credentials through a project SSH target for both gateways.

## Impact

No changes to host configuration, Vault policy or deployment.
