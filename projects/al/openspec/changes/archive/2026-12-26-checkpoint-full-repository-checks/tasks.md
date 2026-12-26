- [x] Exercise abrupt process exit, unchanged and changed candidates, complete phase coverage and private checkpoint permissions.
- [x] Persist and verify resumable checkpoints through the ordinary audit entry point.
- [x] Validate the runner, its operating guidance and the owner-local change.

The interruption fixture exited during the second phase. The original implementation failed because no checkpoint existed. The corrected entry point retained the first build and executed the five remaining fixture phases. It refused reuse after a worktree edit, an untracked addition and a new commit with identical target counts. The fixture emits the two JSON reports as test outputs.

The JSON export fixture covers a new nonignored destination and verifies that a tracked source file retains its original contents after a refused export.

## Archive review

al-checks documents checkpoint resume. Interruption trials in the merged
change verify refusal after edits, new untracked files or a different commit.
