## Why

Flux can share ingress installation with other clusters.

## What Changes

Replace local MetalLB and Traefik releases with the shared Terraform
modules and preserve the release bindings.

## Impact

The workload root keeps the same provider, IP, namespaces and endpoints.
