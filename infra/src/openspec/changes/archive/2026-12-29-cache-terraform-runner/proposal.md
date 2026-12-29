## Why

Even with the AL helpers cached, Terraform commands resolve Go and LLVM for one more launcher.

## What Changes

Register terraform-runner in the shared binary cache and select it for AL Terraform operations. Preserve the source runner for checks.

## Capabilities

### Modified Capabilities

- `local-helper-toolchains` covers Terraform launcher selection.

## Impact

The repository uses the existing local toolchain mechanism. No new dependency or host deployment.
