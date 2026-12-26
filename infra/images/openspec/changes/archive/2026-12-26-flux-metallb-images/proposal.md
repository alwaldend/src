## Why

The Flux workload root needs the pinned MetalLB image digests.

## What Changes

Expose the existing image inventory to the Flux Terraform package.

## Impact

Only Bazel visibility changes. Image contents and publication stay unchanged.
