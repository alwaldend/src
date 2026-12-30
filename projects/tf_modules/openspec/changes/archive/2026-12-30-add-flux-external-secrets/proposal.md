## Why

Workload roles need to read exactly one Vault OIDC client.

## What Changes

Expose the existing client read policy name for reuse by Kubernetes authentication roles.

## Capabilities

### New Capabilities

- `vault-oidc-provider` gains a reusable policy output.

## Impact

No new policy or credential output is required.
