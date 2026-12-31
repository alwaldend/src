## Why

Manual ARM64 Android builds need temporary x86-64 compute capacity without
changing the workstation or the shared CI runner.

## What Changes

- Add a disabled-by-default Terraform root for one preemptible Yandex VM.
- Restrict SSH to one operator address and document manual teardown.

## Capabilities

### New Capabilities

- `preemptible-build-vm` covers the optional developer machine and its lifecycle.

### Modified Capabilities

None.

## Impact

Only the new root uses the dev folder credential and its own Terraform state.
The companion Vault change grants that credential read. Deployment requires separate authorization.
