## Why

Maintainers checking a dependency need to find its declaration, distinguish the
requested version from the resolved version, and identify the correct update
command. The repository has several independent uv and pnpm workspaces alone.

## What Changes

`report` shows available updates and can save the plan. Configure the
directories each manager searches in `tools/deps_updater/config.json`. New locks
under those directories follow the manager's existing discovery rules.
`update` applies every entry in a supplied plan, or generates a plan for all
eligible updates and applies it in the same invocation. Start with registered
binary toolchains that download GitHub release assets. Discover the publisher,
tag and platform asset names from each toolchain's configuration. Verify the
selected release and every affected asset. Both commands share a worktree-local
cache that reuses completed fetches for 24 hours. Use the ruleset's offline
CLI to inspect locks and write the verified toolchain group in staging.
Delegate subsequent package operations to pnpm, uv,
and Bazel. Apply one seven-day minimum release age across ecosystems and
verify publication times wherever the owning tool cannot enforce it.

## Capabilities

### New Capabilities

- `dependency-updates` covers discovery, version reporting, and plan-based updates
  through owner-specific workflows.

### Modified Capabilities

None.

## Impact

The command operates on a developer checkout. The coordinator lives in
`tools/deps_updater`. The updater configuration owns discovery scope and
release age. The binary toolchain ruleset continues
to own its lock format and offline editor.
