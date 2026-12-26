## Why

Flux builds the Operator ingress archive by hand and collects the instance
sources separately.

## What Changes

- Use Helm targets for both charts and declare the shared library dependency.

## Impact

Preserve the workload root's archive, metadata and source directory paths.
