## Why

Image builds and publishing need a repository owner and a dedicated Vault identity.

## What Changes

- Add the `infra/images` project, its documentation, and its AL configuration.
- Declare a standalone Vault AppRole for the project.

## Capabilities

### New Capabilities

- `images-project` defines the project boundary and its Vault identity.

### Modified Capabilities

None.

## Impact

Bazel packages the project authentication, Terraform root, and documentation.
Image recipes, build jobs, and publishing destinations are outside this change.
