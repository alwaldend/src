## Why

The retired Flux workload root was the only consumer of the discovery chart filegroup.

## What Changes

Remove that filegroup and document the inactive Operator backend.

## Impact

The discovery package, its test and both DNS routes stay in place.
