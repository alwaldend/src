## Why

The Talos package still uses the deprecated `tools/rules_*` naming pattern and standalone release module. It is a regular Bazel package with a root `defs.bzl`.

## What Changes

- Move the package from `tools/rules_talos` to `tools/talos`.
- Move its rule definitions and toolchain type to the package root and remove the standalone release module.
- Update labels, Go import path, documentation, transitive visibility, root module include, and consumer references.
- Keep the public rule API and generated behavior unchanged.

## Capabilities

Migration only, with no runtime capability delta; `skip_specs` is true.

## Impact

The Talos package, its launcher, toolchain registration, NoCloud consumer references, documentation, and OpenSpec workspace. No new dependencies.
