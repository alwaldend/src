## 1. Dependency integration

- [x] 1.1 Add the pinned release lock, module fragment, and internal alias; verify the downloaded SHA-256 and build the alias.
- [x] 1.2 Document upstream provenance and local RIFE usage; verify the documented version and device commands on this host.
- [x] 1.3 Regenerate the root module and reconcile its lock through the owning tools; inspect the diff for unrelated changes.

## 2. Verification and delivery

- [x] 2.1 Run package validation, buildifier, and a local interpolation sample; verify frame counts and representative output, recording results in task scratch.
- [x] 2.2 Review the final source diff and record verification evidence for repository delivery.

## 3. Retained rental installation

- [x] 3.1 Expose the resolved native AppImage to the owning image-generation Ansible package, preserving the existing pin and verifying the packaged artifact's ELF header and checksum.

## Archive review

The 6.4.0 AppImage lock, launcher and portable artifact match the documented
RIFE and Vulkan workflow and image-generation consumer.
