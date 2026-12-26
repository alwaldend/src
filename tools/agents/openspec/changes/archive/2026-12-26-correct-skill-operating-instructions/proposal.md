## Why

Review findings identified instructions that diverge from the repository's deployment, theme, executable, discovery, and change-review contracts.

## What Changes

Correct the Hugo, Android, and AL instructions and their supporting documentation. Preserve the F-Droid data directory when launching the existing wrapper through Bazel.

Exercise the repository's committed-review policy with a dirty worktree in the
review evaluation case. Direct README readers to the policy in their checkout.
Check the routes maintained by `infra/src/openspec/changes/archive/2026-12-26-correct-agent-instructions`
against the declared discovery catalog at repository validation time.

## Capabilities

### New Capabilities

None. This change restores documented workflows.

### Modified Capabilities

- `project-agents` gains a check for missing and obsolete skill routes.

## Impact

Agents can follow the documented repository entry points from the checkout and its generated skill catalog. Existing deployment and publication policies still apply.
