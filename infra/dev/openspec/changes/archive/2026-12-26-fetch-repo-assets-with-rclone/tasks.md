## 1. Host readers

- [x] 1.1 Test both inventory groups with fixture credentials.
- [x] 1.2 Provision the reader, retire the mount and document access.
- [x] 1.3 Validate packaged plays offline.

## 2. Mount retirement

- [x] 2.1 Verify the mount identity and handle disconnected FUSE mounts after service removal.
- [x] 2.2 Verify direct reads and removal on both hosts.

## 3. Steady state

- [x] 3.1 Remove the completed migration tasks and keep only reader provisioning.

## Archive review

Both plays install the read-only reader configuration with mode 0400. The
record verifies retirement of the FUSE mount on both hosts.
