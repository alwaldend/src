## 1. First milestone — binary toolchains

- [x] 1.1 Implement both Go CLI subcommands. Discover tracked binary toolchain manifests. Resolve registrations and invoke `binary_toolchain` for inventory and named groups. Derive the GitHub repository, tag pattern and asset names from all registered groups' active download actions. Report a reason for unsupported mappings.
- [x] 1.2 Add the universal seven-day policy, capture the evaluation time, and apply the effective cutoff in the publisher integration. Implement the shared local fetch cache described in the design. Persist metadata, checksums, and verified assets as each fetch completes. Use per-entry timestamps, 24-hour expiry, and atomic writes.
- [x] 1.3 Implement the versioned JSON plan reader and writer using binary toolchain entries. Validate owner/file identity, owner input digest, declaration IDs, exact targets, and safe output destinations. Reject same-version checksum drift. Only save a plan after discovery completes successfully.
- [x] 1.4 Implement supplied-plan preflight and default plan generation. Verify the planned release and each asset before editing. Transform the exported group, preserve historical archives, and submit it to the staged lock with the current digest. Recheck current policy on saved plans. Validate the staged result before publication.
- [x] 1.5 Verify all planned changes in a disposable checkout, including the shfmt executable version on a supported host. Implement preimage checks, serialized apply, and interrupted-write recovery. Preserve the checkout on missing assets or checksum failure.

## 2. Verify the binary milestone through the CLI

- [x] 2.1 Serve fixed releases for independent GitHub repositories with direct downloads and archived assets. Run report, then run update in a new process with the same cache. Interrupt between two completed fetches and restart. Assert exact request counts for reused and missing inputs, and compare the resulting manifests with an uninterrupted run.
- [x] 2.2 Use a controlled clock to check reuse just before expiry and refetch at 24 hours. Read the entry shortly before expiry to verify the deadline stays fixed. Exercise corrupt bytes, partial downloads, and a failed refresh. Check that cleanup preserves saved plans and recovery files.
- [x] 2.3 Compare bare update with applying a saved plan from the same initial state. Replay a subset plan after listing expiry with a newer release available. Assert zero latest-listing requests and installation of the recorded target. Exercise an empty second run and a stale plan. Retain the report, JSON plan, request counts, and resulting diff as test artifacts.
- [x] 2.4 Configure recursive directory roots per manager in `tools/deps_updater/config.json` alongside the release-age policy. Verify discovery of newly registered locks, disabled managers, and rejection of an entire saved plan when one entry falls outside the current scope.
- [x] 2.5 Render the updater, dependency tools, release sources, and dependency lock in the README. Distinguish staged lock writes, verified lock installation, and planned package resolution.

## 3. Add uv and pnpm workspaces

- [ ] 3.1 Discover each manifest, lock owner, importer or dependency section, and normalized package name. Verify independent workspaces remain distinct. Generate native policy configuration from the repository floor and validate effective settings using each workspace’s pinned resolver.
- [ ] 3.2 Delegate project and dependency operations to pinned uv. Verify its effective artifact cutoff under the Bazel lock action, including a missing-upload-time fixture. Run each owner's lock target and refresh the shared Gazelle projection when applicable. Verify both Python pilots.
- [ ] 3.3 Delegate inventory, exact updates, and frozen validation to the owner pnpm. Exercise multiple importers, peer suffixes, and a too-young transitive release. Run the pinned CLI in the staged tools workspace and check its frozen install. Preserve overrides and report version-keyed patches as manual.
- [ ] 3.4 Exercise a single batch across owners with multiple pins sharing one lock. Verify one resolution per affected workspace, exact subset updates, preservation on a later resolver failure, and recovery after a destination replacement.

## 4. Extend coverage

- [ ] 4.1 Delegate graph resolution and native lock refresh to Bazel. Verify publication age for every changed selection using an authoritative source; keep unprovable targets manual.
- [ ] 4.2 Inventory Maven, Go, Hugo, Ansible, and vendored Cargo files. Identify the declaration, lock owner, regeneration command, and downstream verification before adding write support.

## 5. Verify policy and delegation

- [x] 5.1 At a fixed UTC time, test publication exactly seven days ago, just inside the window, an older eligible alternative, missing timestamps, and a stricter owner policy. Change the policy after saving a plan and verify replay checks the new floor. Test that cached metadata becoming eligible needs no refetch.
- [ ] 5.2 Verify the native pnpm and uv configuration uses the effective floor. Raise and lower the floor in fixtures with inherited settings and explicit stricter overrides. Exercise exclusions, exact pins, and transitive changes; compare the resulting native locks and fail when native or fallback evidence is insufficient.
- [x] 5.3 Record invoked owner tools and their inputs in the end-to-end fixture. Verify the publisher integration supplies the same complete group a maintainer can apply with the offline editor. Check that release failures preserve the checkout and offline edits require no publisher or cache configuration.

## 6. Traefik binary

- [x] 6.1 Update the Linux AMD64 binary from 3.8.0 to 3.8.3, retaining historical archives. The one-time release age exception covers this security release only. Keep the configured seven-day floor unchanged.

## Pending acceptance

Seven tasks remain open. Finish uv and pnpm lock and age-policy tests,
cross-owner batch recovery, Bazel selection checks and the remaining manager
inventory.
