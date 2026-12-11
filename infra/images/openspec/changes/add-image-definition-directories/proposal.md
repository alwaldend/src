## Why

The Images project should own the VM image pins and the existing publishing
workflow.

## What Changes

- Move each VM image pin and its Bazel targets into its directory under
  `infra/images/defs`.
- Move the existing publishing commands and bucket Terraform root into the
  Images project.
- Update the Bazel consumers of the moved image targets.

## Capabilities

This change relocates existing declarations and commands.

## Impact

Image versions and download checksums carry over. Images owns its new
Yandex Cloud publishing destination.
