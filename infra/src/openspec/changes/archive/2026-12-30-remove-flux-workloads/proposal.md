## Why

The retired Flux workload root was the only external reader of the third-party Flux Operator and cert-manager chart inventories.

## What Changes

Remove its Bazel visibility grants. Keep the inventories and publishing rules unchanged.

## Impact

No capability changes. Check that both artifact mirror targets still build.
