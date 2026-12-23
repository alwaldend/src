## Why

The `tools/rules_*` standalone module pattern is deprecated, but the layout and
Bazel skills still present it as the preferred reusable-ruleset shape. New
reusable rules should use ordinary project packages.

## What Changes

- State that the legacy `tools/rules_*` naming pattern is deprecated.
- Prefer a regular `tools/<name>` package with `defs.bzl`, no `rules_` prefix,
  and no release module or release-only machinery.
- Keep standalone release guidance for legacy or explicitly requested modules.

## Capabilities

Procedure update only, with no runtime capability delta; `skip_specs` is true.

## Impact

The canonical `project-layout`, `repo-bazel`, `bazel-nested-module`, and
`repo-gazelle-plugin` skills. No dependency or release changes.
