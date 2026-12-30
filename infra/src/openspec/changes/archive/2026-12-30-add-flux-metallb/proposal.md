## Why

The existing MetalLB mirror supports Helm. Flux needs local manifests for the same release.

## What Changes

Vendor the native MetalLB manifest and license with Bazel and expose the local base to the reusable overlay.

## Impact

No repository capability ID changes. Preserve the existing mirror targets and verify both tracked files against pinned upstream inputs.
