## Why

Cancelling a Terraform command at its approval prompt can leave the Vault state lock behind when Terraform exits before sending an unlock request. Later commands for that state then require operator intervention.

## What Changes

- Release an outstanding lock acquired by the Terraform HTTP backend during orderly plugin shutdown.
- Preserve locks owned by other invocations and locks that predate ownership tracking.

## Capabilities

### New Capabilities

- `terraform-backend`: Invocation-owned Terraform state lock cleanup.

### Modified Capabilities

None.

## Impact

The AL Terraform backend plugin and its existing Vault KV v2 lock record. The Terraform HTTP request format and Vault policy stay compatible.
