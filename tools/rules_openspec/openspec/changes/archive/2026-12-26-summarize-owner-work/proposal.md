## Why

Finding the next step for a known change takes separate queries for task progress, artifact dependencies and instructions. Most of the returned text is unrelated to that decision.

## What Changes

- Add a compact, read-only summary to the repository launcher.
- Preserve the existing work list, acceptance boundary and full upstream commands.

## Capabilities

### Modified Capabilities

- `project-rules-openspec` — report one active change's next step with its progress and evidence.

## Impact

The launcher and its documentation and tests change. There are no new dependencies.
