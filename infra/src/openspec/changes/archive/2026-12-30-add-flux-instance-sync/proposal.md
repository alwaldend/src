## Why

The vendored operator manifests currently grant access to the parent Kustomization package. The Flux Operator overlay is moving into its own package.

## What Changes

Grant the new overlay package access to the existing manifest file group.

## Impact

No repository capability or upstream input changes. Verify both the operator inventory and Terraform bootstrap through the new owner.
