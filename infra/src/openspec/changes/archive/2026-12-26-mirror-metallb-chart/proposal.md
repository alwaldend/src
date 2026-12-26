## Why

Flux can install MetalLB after the cluster starts. The chart needs a
verified source in the existing Forgejo Helm mirror.

## What Changes

Add a pinned upstream chart to the third-party mirror workflow and provide
layer 2 values that select the corresponding Forgejo images. Keep Talos
provisioning independent of Kubernetes add-ons.

## Capabilities

This extends the inventory covered by the existing artifact mirror workflow.
No shared behavior changes.

## Impact

Verify the archive and render it locally. Publishing artifacts, configuring
Flux sync and deploying a release remain separate operations.
