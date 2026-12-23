## Why

The Android Repo package still uses the deprecated `tools/rules_*` naming pattern. It is a regular Bazel package rather than a published standalone ruleset.

## What Changes

- Move the package from `tools/rules_repo` to `tools/repo`.
- Update its labels, Python import path, generated lock comment, GrapheneBook references, and checkout fixture paths.
- Keep the public extension and rule APIs unchanged.

## Capabilities

Migration only, with no runtime capability delta; `skip_specs` is true.

## Impact

The Repo package, GrapheneBook consumer references, generated lock comment, and OpenSpec workspace. No new dependencies or release module.
