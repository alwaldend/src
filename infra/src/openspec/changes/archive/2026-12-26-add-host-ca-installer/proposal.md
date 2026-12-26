## Why

Developers need a way to trust the repository's TLS certificate authorities
on Ubuntu and Fedora workstations without running Ansible.

## What Changes

- Add a runnable Bazel target that installs the checked-in root and server
  intermediate certificates and refreshes the local system trust store.

## Capabilities

### New Capabilities

- `host-ca-installation` covers the standalone host trust-store installer.

### Modified Capabilities

## Impact

The certificate package supplies the existing public certificates to a
local installer in `tools/file_installer`.
