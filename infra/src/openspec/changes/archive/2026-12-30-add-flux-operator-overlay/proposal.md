## Why

The local Flux Operator base is available to Kustomize on disk. A Bazel test also needs its inputs inside the sandbox.

## What Changes

Expose the two files of the existing base to the Kustomization package for offline rendering.

## Impact

The third-party-flux-mirror capability keeps its existing behavior. Verify both the generated freshness tests and the consuming overlay test. The upstream files stay unchanged.
