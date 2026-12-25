## Why

Ingress diagnostics should use the same credentials as project automation.

## What Changes

Teach repo-infra to use the owning project SSH identity and cover DC1 ingress in an evaluation.

## Impact

No changes to host configuration, Vault policy or deployment.
