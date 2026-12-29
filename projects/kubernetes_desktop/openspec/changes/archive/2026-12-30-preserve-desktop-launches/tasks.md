## 1. Keep deployed images available

- [x] 1.1 Cover replacing the build output and staging more than one revision.
- [x] 1.2 Serve the session cache and update it before redeployment.

## 2. Handle immediate relaunches

- [x] 2.1 Reproduce an exit hidden by stale Job status.
- [x] 2.2 Recheck a conflicting launch and preserve duplicate click handling.
- [x] 2.3 Verify the guest lifecycle and document the behavior.

## Evidence

The cache test replaced the build output and ran a deploy with a missing
overlay. Both sets of blobs and digest manifests survived the failed apply.

The connected KVM test reproduced a missed activation with Job checks
alone. A terminated container was still in a Running pod with a Ready
Job. The catalog tests cover that response, delayed exit accounting and
duplicate clicks. With the pod check in place, the guest test signaled
Firefox to exit, immediately activated the launcher twice and verified
that one replacement reopened the same profile database. Shutdown
removed the entire session directory.

## 3. Cover concurrent updates

- [x] 3.1 Snapshot the overlay before boot and reject unstaged image pins.
- [x] 3.2 Preserve a running browser when readiness lags a template change.
- [x] 3.3 Copy symlinked Bazel runfiles into independent regular files.

The boot regression test replaced the source overlay and verified that
the snapshot retained the original pins and resources. A second snapshot
with a missing digest failed. The launch tests exercised both a running
container and a waiting one under identical stale Job readiness.

The connected sandbox exposed individual symlinks. The snapshot test
now replaces their targets and confirms the copy stays unchanged. It
also rejects a staged manifest with a missing layer.
