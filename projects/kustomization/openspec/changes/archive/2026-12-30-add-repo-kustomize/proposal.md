## Why

Deployment authors need a reproducible way to manage vendored resources and deliver credentials without placing secret values in Git.

## What Changes

Add the repo-kustomize skill and discovery entry. Document the first-party project layout, Bazel source updates in third_party, Vault-backed ExternalSecrets and Terraform bootstrap exception.

## Capabilities

### Modified Capabilities

- `project-kustomization` owns the authoring workflow for first-party deployments.

## Impact

Guidance and offline tests only. Existing manifests, credentials and cluster resources stay in place.
