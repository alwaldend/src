## Why

GrapheneBook needs a way to invoke Android's platform build without inheriting an interactive developer shell.

## What Changes

Add a reusable Bazel rule for executing Soong against declared sources and publishing selected outputs.

## Capabilities

### New Capabilities

- `soong-build` controls product selection, build identity and artifact collection.

## Impact

The rule lives under tools/rules_soong. It introduces no Android download or new dependency.
