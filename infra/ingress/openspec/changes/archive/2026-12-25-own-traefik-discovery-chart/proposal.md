## Why

The shared gateways determine which Kubernetes permissions they need.

## What Changes

Move the discovery chart and its usage notes to ingress. Keep the Flux
workload root responsible for installing the same release.

## Impact

Flux installs the packaged chart with the shared library. Permissions stay the same.
