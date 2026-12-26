## 1. Read-only mounts

- [x] 1.1 Exercise the packaged role with synthetic configuration and invalid input.
- [x] 1.2 Package the pinned rclone binary and manage encrypted credentials, access and service lifetime.
- [x] 1.3 Validate the collection, documentation and consuming plays without deploying.

## Historical outcome

57065b90a installed the role. 6bf270729 removed it after consumers migrated to
direct reads. The collection no longer ships the mount role.
