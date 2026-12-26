## Why

Images was the only caller of the Packer rules and plugins.

## What Changes

Remove the rules, CLI, Vates and Yandex plugin packages, local patch and
plugin build dependencies. Regenerate module and visibility metadata.
Provide a reusable Go publisher for prepared disks in tools/yc_image.

## Capabilities

### New Capabilities

- `base-image-dependencies` — Resolve base image consumers without a Packer toolchain.

## Impact

Keep unrelated toolchains and existing base image pins unchanged.
