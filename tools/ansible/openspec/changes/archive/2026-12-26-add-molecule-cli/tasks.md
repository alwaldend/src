## 1. Package and validate the CLI

- [x] 1.1 Add the approved Molecule pin and regenerate the Ansible lock.
- [x] 1.2 Expose and document the Bazel CLI using packaged Ansible commands.
- [x] 1.3 Verify the reported versions and run a localhost scenario through
      convergence, idempotence, and verification.

## Archive review

The pinned Molecule 26.11.1 entry point supplies sibling Ansible binaries in a
private directory and is consumed by QEMU tests.
