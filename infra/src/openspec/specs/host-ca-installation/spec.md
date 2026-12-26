# host-ca-installation Specification

## Purpose

Developers can install the repository's TLS certificate authorities in a
local system trust store using Bazel.

See [`data/ssl/alwaldend.com/BUILD.bazel`](../../../../../data/ssl/alwaldend.com/BUILD.bazel).

## Requirements

### Requirement: Standalone CA installation

The repository SHALL provide a runnable Bazel target that installs its
checked-in root and server intermediate CA certificates without Ansible.

#### Scenario: Run as a regular user with sudo access

- **WHEN** a regular user runs the target on Ubuntu or Fedora
- **THEN** the installer invokes `sudo` for the privileged installation

#### Scenario: Install on Ubuntu

- **WHEN** an administrator runs the target on Ubuntu
- **THEN** it installs both certificates as separate `.crt` files in
  `/usr/local/share/ca-certificates` and runs `update-ca-certificates`

#### Scenario: Install on Fedora

- **WHEN** an administrator runs the target on Fedora
- **THEN** it installs both certificates in `/etc/pki/ca-trust/source/anchors`
  and runs `update-ca-trust extract`

#### Scenario: Unsupported distribution

- **WHEN** the target runs on an unsupported distribution
- **THEN** it reports the unsupported distribution and exits before writing
  any certificate

#### Scenario: Retry a failed refresh

- **WHEN** the administrator reruns the target after a trust-store refresh
  failure
- **THEN** it refreshes the trust store again even if both files are already
  present
