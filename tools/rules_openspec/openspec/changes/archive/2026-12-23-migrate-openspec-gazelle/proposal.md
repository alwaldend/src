## Why

The OpenSpec Gazelle extension still uses the deprecated `tools/rules_*` project naming pattern. It is a regular Bazel package rather than a published standalone ruleset.

## What Changes

- Move the extension from `tools/rules_openspec_gazelle` to `tools/openspec_gazelle`.
- Update its Go import path, root Gazelle dependency, and documentation links.
- Keep the extension API and generated declarations unchanged.

## Capabilities

Migration only, with no runtime capability delta; `skip_specs` is true.

## Impact

The OpenSpec Gazelle package, root Gazelle binary, and OpenSpec documentation link. No new dependencies or release module.
