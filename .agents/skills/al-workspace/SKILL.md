---
name: al-workspace
description: >-
  Verify the task branch and linked worktree before writing, select owner-local
  OpenSpec work, contain scratch, and diagnose Git LFS status failures.
---

# Prepare a task workspace

## Verify isolation before the first write

Run these read-only checks inside the sandbox, including before writing scratch.

```sh
git rev-parse --show-toplevel --abbrev-ref HEAD --git-dir --git-common-dir
git --no-optional-locks status --short --branch
```

Record root, branch and both Git directories. Require a dedicated feature
branch in its own linked worktree. Reuse the supplied task branch and worktree.
Inspect a bounded worktree inventory only if ownership or placement is unclear.
Protect unrelated changes and history. The default checkout and branch are
read-only unless explicitly authorized for this exact task. If necessary,
create an isolated checkout within scope or ask when no authorized location
exists. Recheck mutable state after interruption or changes to authority,
branch or candidate.

If status fails cleaning a hydrated Git LFS object because opening a temporary
file under shared `lfs/tmp` reports a read-only filesystem or permission
denied, request approval for that exact status command outside the sandbox
in the same worktree. Keep filters and storage intact. Diagnose other errors
on their own evidence.

## Select work and contain scratch

Before source or configuration edits use `$al-openspec` to reuse or create a
matching change in the owning workspace, even for small edits. Keep records
proportional. A read-only question needs no change. Neither step adds authority.

Keep downloads, reports, logs, caches, extracted archives, temporary files
and tool I/O in ignored `out/<task>/` in the applicable workspace. Set
`TMPDIR`, `TMP` and configurable tool caches there. Use shared temporary
locations such as `/tmp` or `/var/tmp` only if a tool cannot use workspace
scratch at all. State why and clean up your own residue. Restrict any
secret-bearing scratch per `$repo-secrets` and never promote it as evidence.

At handoff remove only your own unneeded scratch. Preserve unrelated work.
Use `$al-delivery` for publication.
