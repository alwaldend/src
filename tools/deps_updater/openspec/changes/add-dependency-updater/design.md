## Context

The first integration handles registered binary toolchains that fetch GitHub
release assets. Each configuration ties a selected version to platform-specific
download URLs and integrity values. For example, the shfmt lock points to
versioned executable assets and the GitHub CLI lock selects a release archive.
Later adapters will cover package-manager workspaces.

A lockfile describes a resolution for a particular workspace. For example,
`tools/py/uv.lock` and `tools/ansible/uv.lock` have separate manifests and
update targets. Likewise, `tools/pnpm-lock.yaml` and
`projects/mcp_cordis/pnpm-lock.yaml` belong to separate pnpm workspaces.

## Goals / Non-Goals

Support named direct dependencies first. Report other detected lockfile families
as outside current coverage. Transitive-only upgrades, scheduled runs, and PR
creation are outside the first release.

## Decisions

The `report` command discovers supported workspaces and reports each
dependency's workspace, name, declared constraint, locked version when available,
and eligible upstream version. Use the ecosystem's version ordering, exclude
prereleases and withdrawn versions initially, and distinguish candidates outside
the declared range. Distinguish lookup failures from current dependencies.

Both commands use the same planner. For every eligible update it records the
workspace, dependency, expected current declaration and resolution, and exact
target version. `report` displays the result without editing dependencies.
`report --plan FILE` also writes the machine-readable plan to the named file.

`update --plan FILE` uses that file as its complete input. Omitting an entry
excludes that direct dependency from the requested updates. A newer release
appearing after the report does not change a planned target. Reject an unreadable,
invalid, or stale supplied plan before applying changes. A valid empty plan is
a successful no-op. Bare `update` generates a fresh plan for every eligible
update in the supported workspaces and immediately applies that same plan.

If discovery fails for a supported dependency, report the lookup error and stop
before saving a plan or applying updates from successful lookups.

Group entries by owning manifest and lockfile. Stage the planned declaration
edits together, then resolve each affected workspace once. Owner workflows may
also update transitive resolutions and derived files needed by those entries.
Verify the full batch before publishing its changes to the checkout.

### Ownership and discovery

The Go entry point is `bazel run //tools/deps_updater -- report`
or `-- update`. The coordinator owns discovery, repository policy, saved plans,
staging and recovery. Each adapter invokes a pinned owner tool with an explicit
working directory and argument vector. Prefer machine-readable native output
for inspection, candidate selection, declaration edits, resolution and verification.
Use a targeted reader or metadata lookup only for a documented gap in that tool.

Read `managers` from `tools/deps_updater/config.json`. Each manager maps to an
array of recursive directory roots relative to the repository. A root of
`"."` includes the whole checkout. An omitted manager or empty array disables
that manager. An empty `managers` object disables all discovery. The
repository sets the binary toolchain roots to `projects`, `third_party`,
and `tools`. Each manager discovers its own locks within its roots.

Start with a NUL-delimited Git inventory and map in-scope files to their active consumers.
For binaries, follow module-extension lock registrations and selected toolchain
names, including renamed registrations. Inspect each selected group's current
download actions to identify a GitHub publisher and the corresponding release
assets. Treat unmatched examples, legacy inputs, and groups whose assets cannot
be identified or verified as report-only. Distinguish pnpm workspace
importers and independent uv roots. Return a reason for each manual entry.

### Schema review and decision

**Revise the updater plan; retain the binary lock format.** The binary
ruleset selects archives by toolchain name and version. Two occurrences of
a version in a lock therefore have a purpose, but a hand edit can leave the
selection inconsistent. A lock may contain several toolchains, ordered
download/extract/execute actions, platform constraints, and runtime-file globs.
The ruleset's example and the Selene lock exercise these cases. Flattening this
structure would require migrating producers, consumers and fixtures, without
helping the updater replay an exact target. The offline editor validates the lock structure and preserves the existing
format. Publisher integrations use that editor to read and write complete
groups.

The earlier flat plan copied workspace, manifest, section and a list of resolved
versions into every row. It could not detect a changed shfmt checksum at the same
version, or associate a pnpm peer variant or uv marker with its resolution.
Embedding native lock snapshots would make plans larger and harder to review.
Use a versioned JSON envelope grouped by owner input, with an owner-defined
declaration ID, human-readable source and target versions, and a digest for
staleness. For example, with an illustrative target version:

```json
{
  "schemaVersion": 1,
  "owners": [
    {
      "tool": "binary_toolchain",
      "file": "third_party/com_github_mvdan_sh/binary_toolchain.json",
      "inputSha256": "e5870203d14a10930db01a84459e7e144570f500978081ce04471a0088b43de9",
      "updates": [{ "id": "shfmt", "from": "3.12.0", "to": "3.13.0" }]
    }
  ]
}
```

For a single lock, hash its exact bytes. For a multi-file workspace, the
adapter enumerates its tracked resolution inputs and computes a deterministic
digest over sorted repository-relative paths and length-prefixed contents.
Accept a conservative stale-plan error after an unrelated edit in that owner.
Native tools expand declaration IDs to their importer, section, marker or
toolchain. The coordinator accepts only known tool IDs, registered relative
paths and unique declaration IDs with exact targets. The adapter verifies the
input digest and current identity before writes. A maintainer can remove
entries or groups to form a subset. Plans carry no commands, download URLs,
credentials, or authority to relax release policy.

Write a requested plan to a temporary sibling and rename it only after successful
discovery. Reject output paths colliding with owner inputs or generated files,
including through symlinked directories. Replaying a plan checks its exact
targets, current manager directory scopes and current release-age policy
without asking for the latest release. Reject the entire plan before edits if
any entry falls outside its manager's current scope.

### Universal minimum release age

Set the repository floor in `tools/deps_updater/config.json` with
`minimumReleaseAgeHours: 168` (seven days). The fetch cache expires after
24 hours independently. At command start capture one UTC evaluation time.
For each owner use the stricter of the repository minimum and its native
minimum. A release qualifies when its authoritative publication time is at
or before the resulting cutoff, including equality. Report the newest otherwise
eligible mature version even when the newest release is too young. If all
candidates are too young, report that outcome without scheduling an update.

Enforce the floor on every newly selected release, including changed transitive
resolutions, at planning where knowable and on the staged result before apply.
During saved-plan replay, use current policy and the exact recorded target.
A now-ineligible target fails the batch. Cache source publication timestamps
and recompute eligibility each run. Cache fetch time, tag dates, local file
times and plan contents cannot establish a publication date.

Project the policy into native workspace configuration where supported, using a
generator and a freshness check so the repository floor has one maintained
source. Keep optional overrides in whole hours, keyed by workspace directory.
On onboarding, record any stricter native value as an explicit override before
taking ownership of the generated field. Generate just that field from the
maximum of the repository floor and explicit override. Check it for drift.
A decrease in the floor then flows through to inheriting workspaces, and an
intentional stricter override survives. Preserve unrelated native settings. Where an exclusion, existing lock,
exact-pin command or resolver version weakens enforcement, verify affected
versions against authoritative metadata before accepting the diff. Treat missing
or ambiguous evidence as age unknown and report it for manual investigation.
A lookup error aborts planning; a supplied plan with unverified age fails before
writes. Never silently substitute a different target during replay.

### Local fetch cache

Keep the cache in the caller's ignored `out/deps_updater/cache/v1/`, outside
per-run staging and recovery directories. Pass that same path to the fetcher
for both commands and every staged workspace. Persist each completed fetch
immediately so progress survives interruption between assets or workspaces.

Cache successful public release listings, version-specific release metadata,
publisher checksums, and verified binary assets. Key metadata by upstream
source, request identity (including release and platform where applicable),
and representation. Key asset bytes by the expected SHA-256 from the publisher.
Recheck the digest on reuse. A metadata hit during `report` does not require
downloading the binary. When applying a supplied plan, request only the
recorded release and any missing checksum or asset. Later adapters can reuse
this fetcher for metadata; their native resolvers retain their own caches.

Record the successful fetch time per entry. Use a fixed **24-hour lifetime**
measured from that time; a read does not extend it. On each invocation prune
expired entries opportunistically, and check freshness again on every read.
At 24 hours refetch on demand. Treat corrupt entries as misses. If refreshing
fails, surface the upstream error and preserve the original checkout and saved
plan. Persist only complete, validated results via temporary sibling files and
atomic rename. Partial downloads and failed requests never become cache hits.
Cache cleanup operates only inside the cache directory, leaving saved plans
and apply recovery records available across restarts.

### Owner workflows

1. **Binary toolchains first.** Use the offline ruleset CLI to inspect registered
   locks and export each selected group with `get`. Extract the repository,
   tag pattern and asset names from direct GitHub release URLs in `download`
   and `download_and_extract` actions for the active version. A group can
   select multiple platforms or multiple assets from the same release. Preserve
   a fixed tag prefix and match static or version-dependent asset names against
   the release listing. Check the release publication time and asset upload
   times against the effective cutoff. On apply, verify each asset against
   GitHub's SHA-256 digest or the publisher's checksum evidence. Keep unregistered
   groups, non-GitHub sources and ambiguous mappings manual, with a reason.
   Report uses release metadata. Replay fetches the exact recorded release.
   Build the replacement bundle from the exported group, retaining historical
   archive versions and unrelated actions. Pass it to `put` for the staged lock
   with the expected destination digest. When several names share one file,
   check the saved plan's digest once up front and use the current staged digest
   for each write. Run `validate`, check the resulting group and verified
   assets against the plan, and build the registered binaries compatible with
   the host. For shfmt also run the version command on its supported host.
   [Offline binary CLI contract](../../../../rules_binary_toolchain/openspec/changes/archive/2026-12-26-add-binary-toolchain-lock-cli/design.md)

2. **uv.** Use the owner-pinned uv for project inspection, candidate lookup
   and exact declaration edits, preserving the existing group and extras. Group
   edits without syncing an environment, then use the owner's Bazel
   `uv_lock.update` workflow to generate the native lock. For `tools/py` also
   refresh and test the Gazelle projection. Apply `exclude-newer` through the
   owner configuration or the declared lock action inputs. Prove the pinned
   rule passes it to uv. uv evaluates distribution upload times. Inspect changed
   artifact evidence when index metadata or owner exceptions leave a gap.
   Pilot `fonttools` and `pycdlib` in independent workspaces.
   [Repository Python workflow](../../../../py/README.md) · [uv resolution](https://docs.astral.sh/uv/concepts/resolution/#reproducible-resolutions)

3. **pnpm.** Use the workspace-pinned CLI for inventory, outdated reporting,
   publication metadata queries, exact package updates and frozen verification.
   Pilot `three` via `//tools/pnpm` with the staged workspace's absolute
   `--dir`. Pass explicit package/version selectors and the intended importer,
   use lockfile-only resolution, disable lifecycle scripts, and preserve the
   dependency section, overrides and patches. Verify those options with the
   pinned CLI fixture. Versions tied to unhandled Bazel patches remain manual.
   With pnpm 10.22.0 the setting is `minimumReleaseAge` in minutes in
   `pnpm-workspace.yaml`. Convert the effective minimum from hours to minutes
   when generating this field. pnpm writes `pnpm-lock.yaml`. Check the effective setting, including exclusions.
   A report command that only returns the latest release needs the version
   history and publication timestamps to find an older eligible candidate.
   [Repository JavaScript workflow](../../../../js/README.md) · [pnpm 10 settings](https://pnpm.io/10.x/settings#minimumreleaseage)

4. **Bazel modules.** Start with literal `bazel_dep` declarations. Use Bazel
   for module resolution, graph inspection and lock regeneration. Use the existing
   Starlark parser only for a literal edit the pinned tool cannot perform.
   Registry metadata lists versions and yanks without requiring publication
   timestamps. Require authoritative publication evidence for the registry
   version before scheduling or applying it; otherwise show age unknown.
   [Bazel registry format](https://bazel.build/external/registry)

For subsequent coverage, inventory root and component Maven locks, the Hugo
and Ansible JSON locks, Go module requirements with their checksum files, and
vendored Cargo locks. Record each owner's update procedure before enabling
writes. A vendored lock may need to travel with its upstream source revision.

## Risks / Trade-offs

Use a disposable checkout under ignored `out/deps_updater/` to run owner
commands from a complete repository. Start from the caller's HEAD. Check for
local changes to owner inputs, resolver configuration, or expected outputs
before staging. Refuse an affected workspace whose inputs cannot be reproduced.
Keep unrelated edits in the caller's checkout. Take the preimage of every
destination and preserve file modes.

Once all resolvers finish, enumerate the staged diff and check it against
the owner outputs: manifests, locks, and known derived files. Compare the
direct declarations with the plan, verify each resolved target, and reject
unexpected files. An error here discards staging before any caller file
changes. An empty plan exits before creating a checkout or invoking a resolver.

Serialize competing applies in the same worktree. Recheck destination
preimages immediately before installing verified files. Follow the per-file replacement pattern in `tools/go_mod/cmd/go_mod`:
write a temporary sibling and rename it into place. A failure between files
can leave part of the batch installed. Record preimages and installed file hashes in a
local recovery journal before the first replacement. On failure, restore
files already installed if they still match the installed bytes. After an
interruption, reconcile the journal before starting another batch and identify
any intervening user edit for manual recovery. Release the worktree lock
and remove task-owned staging after successful verification or recovery.
