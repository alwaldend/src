## Why

The module mixes generated network policy, templates and YAML splitting.
Callers need to share Talos configuration across a cluster and override
settings for individual roles and nodes.

## What Changes

Replace the unreleased patch inputs with ordered common, role and node
patches. Keep the XCP-ng disk layout and initial network setup in the
module. Let callers supply DNS resolvers and API access rules.

## Capabilities

### Modified Capabilities

- `project-tf-modules` will support layered Talos configuration.

## Impact

Only the Talos module, its package, tests and usage example change. No
Terraform roots consume this module yet.
