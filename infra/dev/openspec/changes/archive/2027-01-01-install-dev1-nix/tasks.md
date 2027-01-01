## 1. Host Nix

- [x] 1.1 Request the two Fedora CLI packages under a dev1-only tag.
- [x] 1.2 Verify the packaged task selection and Ansible syntax.
- [x] 1.3 Document activation and rootless store limitations.

## Verification

The packaged workstation play initially selected no tasks under the
Nix tag. It now selects the single RPM-OSTree task for dev1. The
runner play selects no tasks. The Ansible syntax test passed.

These checks verify provisioning configuration. Inspect the pending
deployment after staging and the active binaries after reboot.
