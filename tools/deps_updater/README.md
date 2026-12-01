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

The planned first integration finds shfmt releases and verifies each selected
asset. It uses the [binary toolchain CLI](../rules_binary_toolchain/README.md#binary-toolchain-cli)
to read and write a named group in a staged lock. Later integrations will
delegate package operations to pnpm, uv, and Bazel.

The coordinator, publisher integration, and release policy are planned. The
design calls for a seven-day minimum release age and a local cache that reuses
completed fetches for 24 hours after each fetch.

Start with the [implementation checklist](https://github.com/alwaldend/src/blob/master/tools/deps_updater/openspec/changes/add-dependency-updater/tasks.md).
The [design](https://github.com/alwaldend/src/blob/master/tools/deps_updater/openspec/changes/add-dependency-updater/design.md) identifies the first
supported workspaces and the update procedure for each.
