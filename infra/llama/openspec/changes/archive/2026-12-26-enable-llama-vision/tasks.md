## 1. Runtime deployment

- [x] 1.1 Configure the pinned projector through Ansible and verify the active modalities.
- [x] 1.2 Validate the packaged playbook and verify an authenticated image completion on the existing rental.

## Current behavior at archive

The worker verifies the projector before startup. Terraform selects --mmproj
for AtomicChat and --no-mmproj for profiles without a projector.
