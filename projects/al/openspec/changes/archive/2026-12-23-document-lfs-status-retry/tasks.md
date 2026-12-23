## Workspace guidance

- [x] Identify the LFS temporary-directory error and the single command to retry.
- [x] Add an evaluation case for preserving normal filters and limiting escalation.
- [x] Route status failures during initial inspection to the scoped retry.
- [x] Exercise the clean and modified cases in a real sandboxed linked worktree.

The [workspace fixture](../../../../skills/al-workspace/evals/README.md#reproduce-the-lfs-status-failure)
reproduced the read-only LFS failure for both file states. The scoped retry
reported a clean checkout for the hydrated object and one modified file for
the edited object.
