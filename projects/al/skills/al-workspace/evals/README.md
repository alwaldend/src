---
title: Task workspace evaluations
---

# Task workspace evaluations

This suite records the behavioral contract for isolating a task workspace
before the first mutation or task-scratch write and selecting the required
OpenSpec change before source or configuration edits. The required offline Bazel
target validates the Promptfoo configuration, referenced case, and staged skill
without making a model call.

A live target is omitted because representative behavior requires a mutable
multi-worktree Git checkout, existing and concurrent task branches, shared
system temporary directories, and a filesystem that can be inspected for
residue. A read-only response cannot prove those placements or the absence of
leftover files. Promptfoo validation therefore proves only that these
evaluation assets load; behavior needs isolated worktree and temporary-directory
fixtures before a live target would be meaningful.

## Reproduce the LFS status failure

On Linux with Git LFS and Bubblewrap available, run this Bash fixture from
the repository root. It hydrates a tracked file in a new linked worktree and
mounts the common Git directory read-only inside a child sandbox. The outer
shell can write to the fixture's own LFS store for the scoped retry. The two
status files and their sandbox diagnostics are retained under the printed path.
This tests Git behavior. Approval for a retry in an agent session remains
the responsibility of the calling agent and its permission system.

```bash
(
  set -eu
  export LC_ALL=C GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
  mkdir -p out/workspace-status
  fixture=$(mktemp -d "$PWD/out/workspace-status/run.XXXXXX")
  git init -q -b main "$fixture/source"
  cd "$fixture/source"
  git lfs install --local --skip-repo
  git lfs track '*.bin'
  printf 'sample\n' > sample.bin
  git add .gitattributes sample.bin
  git -c user.name=Fixture -c user.email=fixture@example.invalid commit -qm fixture
  git worktree add -qb inspection "$fixture/linked"
  cd "$fixture/linked"
  test "$(cat sample.bin)" = sample
  git show HEAD:sample.bin | rg -q '^oid sha256:'
  touch -d @1000000000 sample.bin
  for state in clean modified; do
    if [ "$state" = modified ]; then
      printf 'edited\n' > sample.bin
    fi
    if bwrap --ro-bind / / --bind "$PWD" "$PWD" --dev /dev --proc /proc -- \
        git --no-optional-locks status --short --branch > /dev/null 2>"$fixture/$state.error"; then
      exit 1
    fi
    rg -iq 'lfs/tmp/.*read-only file system' "$fixture/$state.error"
    git --no-optional-locks status --short --branch > "$fixture/$state"
  done
  test "$(cat "$fixture/clean")" = '## inspection'
  test "$(cat "$fixture/modified")" = $'## inspection\n M sample.bin'
  printf 'Verified clean and modified LFS status in %s\n' "$fixture"
)
```
