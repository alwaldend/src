## Why

Flux needs a local copy of the External Secrets installation.

## What Changes

Vendor the official release manifest and license via the existing Bazel workflow.

## Impact

Only the release inputs and their local Kustomization are in scope. Verify upstream identity and byte-for-byte regeneration.
