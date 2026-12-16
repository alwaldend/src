## Why

The systemd package still uses the deprecated `tools/rules_*` naming pattern and standalone release machinery. It is a regular Bazel package with a root `defs.bzl`.

## What Changes

- Move the package from `tools/rules_systemd` to `tools/systemd`.
- Move its rule definitions to the package root and remove the standalone release module, release BUILD file, and release-only targets.
- Update labels, Go import paths, documentation, ComfyUI references, license visibility, and OpenSpec docs.
- Keep the public rule API and generated behavior unchanged.

## Capabilities

Migration only, with no runtime capability delta; `skip_specs` is true.

## Impact

The systemd package, launcher, tests, ComfyUI references, documentation, and OpenSpec workspace. No new dependencies.
