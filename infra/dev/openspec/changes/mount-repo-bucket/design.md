## Context

A shared deployment manages the workstation and the serial CI runner.
Both have FUSE and a distinct managed build account.

## Decisions

Use the collection rclone role to run one foreground process per host.
The deployment owns the Vault lookup, backend and inventory settings.
Ansible obtains the shared reader key from Vault on the controller
and encrypts the rclone config with each host's systemd key. The service
owns the mount and gives the build account access through kernel
permission checks. The CI job never needs the deployment token or key.

## Risks / Trade-offs

The build account and root can read the entire bucket. Reconcile both
hosts after rotating the reader key. Keep the service in the host mount
namespace so Bazel sees the same path across worktrees.
