## Why

The retired Flux workload root was the only external reader of the Flux, Flux Operator, cert-manager, MetalLB and Traefik image inventories.

## What Changes

Remove its Bazel visibility grants. Keep the inventories and publishing rules unchanged.

## Impact

No capability changes. Check that all five image publishers still build.
