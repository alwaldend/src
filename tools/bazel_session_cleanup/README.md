# Bazel worktree cleanup

To discard build outputs in a finished linked worktree, run this command from
its root. Ending a Codex session no longer schedules cleanup.

```sh
bash tools/bazel_session_cleanup/hooks/session_end.sh
```

The script queues a transient user systemd service. The worker runs
`bazel --noblock_for_lock clean --expunge_async` in each tracked Bazel
workspace with a `bazel-out` symlink. It skips the primary checkout,
submodules and busy Bazel instances. Source files, Git worktrees and shared
disk caches are preserved. Other idle sessions in the same worktree will
need to rebuild their outputs.

The worker discovers nested workspaces from tracked `MODULE.bazel`,
`WORKSPACE` and `WORKSPACE.bazel` files. Custom convenience symlink prefixes
are unsupported. The script requires Bash, Git, Bazelisk's `bazel` on PATH
and a running user systemd manager. Check the user journal for worker
failures. Busy workspaces are skipped without retry.
