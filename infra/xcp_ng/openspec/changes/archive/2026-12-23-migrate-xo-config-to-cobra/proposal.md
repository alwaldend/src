## Why

The Xen Orchestra configuration CLI dispatches commands and interprets template
import options manually. Use the repository's pinned Cobra library for command
dispatch, argument validation, and help.

## What Changes

Keep the existing operations, environment inputs, and Terraform JSON
protocols. Register `--vhd` on `import-template` and preserve the precedence
of an explicit `XO_TEMPLATE_FORMAT`. Expose help at the command boundary.

## Impact

The implementation belongs to `//tools/xo_config`. Existing XCP-ng Bazel and
Terraform callers retain their command lines.
