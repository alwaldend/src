## 1. Remove the mount role

- [x] 1.1 Remove the role, fixture and test visibility grant.
- [x] 1.2 Verify the packaged deployment excludes the mount role and still provisions the reader.

## Historical outcome

6bf270729 removed the role and fixture and moved consumers to direct reads. No
baseline rclone mount requirement exists to remove.
