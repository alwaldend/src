## Why

Authors can copy existing XCP-ng resources and unintentionally disable
ballooning or diverge from shared VM defaults.

## What Changes

Require the shared VM module in repo-infra and cover the rule in its evaluation.

## Capabilities

### New Capabilities

- `xenorchestra-vm-guidance` governs Terraform VM authoring and migration.

## Impact

Updates the infrastructure skill and its offline evaluation inputs.
