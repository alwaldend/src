## Why

Terraform targets currently have no declared Kustomize provider. The Flux Operator overlay needs a provider that can render local Kustomizations and manage the resulting Kubernetes resources.

## What Changes

Add the requested `kbst/kustomization` Linux AMD64 archive to the existing Terraform provider mirror. Exercise local rendering without contacting a cluster.

## Impact

This extends the list of available providers without changing the mirror contract. Only targets selecting the new label receive the provider. Verify the archive and run the offline provider tests. No live Terraform root or deployment is included.
