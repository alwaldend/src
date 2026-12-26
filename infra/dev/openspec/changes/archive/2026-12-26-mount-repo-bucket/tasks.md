## 1. Host mounts

- [x] 1.1 Verify reader access and render both host configurations with fixture data.
- [x] 1.2 Package pinned rclone, reconcile the credential and enable the read-only service.
- [x] 1.3 Validate both plays, service flags, configuration and documentation offline.

## 2. Shared rclone role

- [x] 2.1 Supply inventory-specific settings and the Vault reader to the collection role.
- [x] 2.2 Verify both host units against the packaged role from PR #336.
- [x] 2.3 Rebase and verify the standalone bucket change after PR #336 merges.

## Historical outcome

Commit 6bf270729 retired the mount on both hosts. The
fetch-repo-assets-with-rclone change and the shared reader task preserve the
current access contract.
