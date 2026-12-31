## Why

A failed VM allocation can leave billable resources. Operators need to inspect
the development folder without invoking Terraform.

## What Changes

- Package the pinned Yandex CLI with the existing dev service account.
- Document read-only inventory and quota checks and record the deployment outcome.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `preemptible-build-vm` gains a diagnostic entry point.

## Impact

Only the dev runner and documentation change. Terraform and Vault grants stay unchanged.
