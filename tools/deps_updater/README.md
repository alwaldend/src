---
title: Dependency updater
description: Planned repository tool for checking versions and updating dependency pins and lockfiles
---

The proposed `deps_updater` tool has two commands:

- `report` lists available dependency updates across supported workspaces.
  Use `report --plan FILE` to save the plan for a later run.
- `update` generates a plan for all eligible dependencies and applies it in
  one invocation. Use `update --plan FILE` to apply exactly the entries and
  target versions in a supplied plan.

The first milestone delegates shfmt updates to a standalone binary toolchain
[lock CLI](https://github.com/alwaldend/src/blob/master/tools/rules_binary_toolchain/openspec/changes/add-binary-toolchain-lock-cli/design.md). Later milestones delegate package operations to pnpm, uv, and Bazel.
The planned repository policy requires releases to be at least seven days old. A local
cache lets a restarted command reuse release metadata and verified downloads
for 24 hours after each fetch.

This package contains the proposal and its validation target. The executable is planned.

Start with the [implementation checklist](https://github.com/alwaldend/src/blob/master/tools/deps_updater/openspec/changes/add-dependency-updater/tasks.md).
The [design](https://github.com/alwaldend/src/blob/master/tools/deps_updater/openspec/changes/add-dependency-updater/design.md) identifies the first
supported workspaces and the update procedure for each.
