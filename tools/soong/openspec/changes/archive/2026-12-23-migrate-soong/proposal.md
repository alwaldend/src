## Why

The Android Soong rules package still uses the deprecated `tools/rules_*` naming pattern. It is a regular Bazel package rather than a published standalone ruleset.

## What Changes

- Move the package from `tools/rules_soong` to `tools/soong`.
- Update its labels, Go import path, documentation, and fixture reference.
- Keep the public rule API and generated behavior unchanged.

## Capabilities

Migration only, with no runtime capability delta; `skip_specs` is true.

## Impact

The Soong package, its launcher, tests, documentation, and OpenSpec workspace. No new dependencies or release module.
