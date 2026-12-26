## Why

The repository's agent instructions group all Blender work under a reference-matching procedure and leave the comparison endpoints ambiguous for committed reviews. The repository-evolution prompt also names a retired CLI invocation.

## What Changes

- Route Blender asset handling and supplied-reference fidelity work according to their scopes.
- Make the requested commit boundaries explicit when directing a review.
- Extend the repository contract to cover conflicting procedures, authority
  by task, recovery from blocked work and test-first fixes found during review.
- Verify the routes with the companion change
  `tools/agents/openspec/changes/archive/2026-12-26-correct-skill-operating-instructions`.
- Use the repository policy for initial reads and the `al-openspec` skill for the supported CLI invocation.

## Impact

The root policy and the repository-evolution OpenSpec prompt change.

## Bazel skill routing

Use the invocation skill for existing targets and add the build-system skill for graph changes. Remove repeated global reading instructions from owner configurations so the task-specific policy in the root applies consistently.

## Simplify the root policy

Consolidate repeated instructions, match tests to failure modes and limit
timeouts and observation records to operations that need them. Keep OpenSpec
mandatory for every edit. The companion change in
`tools/agents/openspec/changes/archive/2026-12-26-add-objectivity-guidelines` covers independent
judgment.
