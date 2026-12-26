## Why

Forgejo run 302 failed starting Bazel. Run 301 also exposed broken build inputs and stale generated files.

## What Changes

Repair the repository build and CI launcher while preserving the existing checks and dependency pins.

## Impact

The repository capability retains its existing contract. Acceptance requires checking the affected targets and distinguishing local results from runner evidence.
