## Why

Maintainers checking a dependency need to find its declaration, distinguish the
requested version from the resolved version, and identify the correct update
command. The repository has several independent uv and pnpm workspaces alone.

## What Changes

Plan two commands. `report` shows available updates and can save the plan.
`update` applies every entry in a supplied plan, or generates a plan for all
eligible updates and applies it in the same invocation. Start with binary
toolchain manifests and shfmt releases. A publisher integration will discover
releases and verify selected assets. Both commands will share a worktree-local
cache that can reuse completed fetches for 24 hours. Use the ruleset's offline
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

The future command will operate on a developer checkout. This proposal adds
documentation and OpenSpec validation under `tools/deps_updater`.
