## Why

Interrupting a full repository audit loses every completed phase from its JSON report. Previously recorded target counts can also match after source changes.

## What Changes

Persist the full phase plan and each completed phase as a private atomic checkpoint. Bind reuse to the observed clean Git candidate, workspace membership, and target counts. Preserve ordinary builds and tests on dirty worktrees.

## Impact

The AL repository-check runner and its operating skill own this change.
