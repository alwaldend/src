---
title: Dependency updater
description: Report and apply updates to registered binary toolchains from GitHub Releases
---

![deps_updater checks releases in Deps and installs verified locks. Dependency tools writes the staged lock and has a dotted arrow to Deps for planned package resolution.](assets/dependency_flow.svg)

The dotted arrow shows planned package resolution through tools such as pnpm.

`deps_updater report` lists the active toolchain versions, eligible upgrades,
and reasons a dependency needs manual attention. To save the eligible updates,
give the plan a filename in an existing directory.

```sh
bazel run //tools/deps_updater -- report --plan out/dependency-plan.json
bazel run //tools/deps_updater -- update --plan out/dependency-plan.json
```

You can remove entries from the saved plan to apply a subset. Replay checks
that every lock is still in scope, checks its digest and the current release
policy, then fetches the exact releases in the plan. A fresh report caches
the selected release metadata, so immediate replay can proceed directly to
the checksums and assets.

Run `bazel run //tools/deps_updater -- update` to generate and apply a plan
for **all eligible updates** in one invocation. The updater stages and verifies
the whole batch before replacing the affected locks. If publication is interrupted,
the next `update` recovers the batch before reading its plan. A `report` during
pending recovery preserves the previous plan and reports the interruption.

### Configuration

The `managers` object maps each manager name to the repository-relative
directories it scans.
Each directory includes its descendants. Use `"."` for the whole checkout.
Omit a manager or give it an empty array to disable it. An empty
`managers` object disables discovery for all managers. [Updater configuration](config.json)

The repository enables `binary_toolchain` under `projects`, `third_party`,
and `tools`. Registering a new binary toolchain with a lock in one of these
directories makes it discoverable on the next run. Other enabled managers
report detected lockfiles for manual updates.

### GitHub release assets

The updater follows the root Bazel module's binary toolchain registrations.
For each active group, it derives the GitHub repository, tag pattern and asset
names from the lock's `releases/download/TAG/ASSET` URLs. For example,
`mvdan/sh` publishes tags of the form `v<VERSION>` with assets such as
`shfmt_v<VERSION>_linux_amd64`. A new toolchain using this URL pattern can be
discovered from its registration. Sources with ambiguous release or asset
mappings remain manual.

The updater queries the public GitHub Releases API. It can use
`GITHUB_TOKEN` for authenticated API requests when the anonymous rate limit
is too low for a repository-wide report.

The default minimum release age is 168 hours (seven days). The updater checks publication
and asset timestamps, selects a stable release with the required assets, and
verifies their SHA-256 values before applying it. Set
`minimumReleaseAgeHours` in the updater configuration to change the
repository policy. An entry in `workspaceOverrides` can set a longer minimum
in whole hours for an owner directory. Both commands reuse completed fetches in
`out/deps_updater/cache/v1/` for 24 hours from each fetch.

The updater prepares the replacement group and calls `binary_toolchain put`
to write the staged lockfile. Existing archive versions remain available.
The updater validates the staged lock, builds the registered binaries
compatible with the host, and checks the shfmt version when selected. It
installs the staged locks in the checkout after verification succeeds.
[Binary toolchain CLI](../rules_binary_toolchain/README.md#binary-toolchain-cli)

The design and implementation checklist cover the planned pnpm, uv, and Bazel
module integrations. [Design](https://github.com/alwaldend/src/blob/master/tools/deps_updater/openspec/changes/add-dependency-updater/design.md)
· [Implementation checklist](https://github.com/alwaldend/src/blob/master/tools/deps_updater/openspec/changes/add-dependency-updater/tasks.md)
