# preemptible-build-vm Specification

## Purpose

Provide temporary x86-64 compute for manual Android builds independently of the workstation and CI.

## Requirements

### Requirement: Explicit rental and manual teardown

A dedicated Terraform root SHALL default to zero resources. Enabling it SHALL
request exactly one preemptible AMD Zen 4 VM at 100% CPU with one auto-deleting
network SSD. The default enabled configuration SHALL use 96 vCPUs, 192 GiB
RAM and a 900 GiB SSD in `ru-central1-d`. It SHALL preserve the existing hosts,
inventory and CI configuration.

#### Scenario: Enable a build host

- **WHEN** the operator enables the VM and supplies an SSH source IPv4 address
- **THEN** the VM uses the shared cloud-init access policy and allows only SSH from that address
- **AND** provisioning has no regular-price fallback

#### Scenario: Set a different size and zone

- **WHEN** the operator supplies a supported CPU count, memory size, disk size and zone
- **THEN** the VM and its disk use those sizes and the subnet matches the VM zone
- **AND** preemption and boot disk deletion stay enabled

#### Scenario: Reject unsafe access

- **WHEN** enabled without a valid single IPv4 address
- **THEN** planning fails before any resources can be created

#### Scenario: End a rental

- **WHEN** the operator applies the disabled configuration
- **THEN** the VM, its boot disk and dedicated network resources are removed
- **AND** a stop or preemption alone leaves the disk billable until teardown

### Requirement: Development folder diagnostics

The builder SHALL provide a diagnostic YC command with a temporary profile
using the dev folder service account and no Terraform backend.

#### Scenario: Check an unsuccessful rental

- **WHEN** an operator requests the folder ID and lists compute resources
- **THEN** the command uses the existing development credential and leaves the caller's profile unchanged
- **AND** a quota access denial does not trigger a fallback identity

### Requirement: Authenticated build session

The development SSH command SHALL use the dev SSH signer and require a
trusted host key for the selected builder address.

#### Scenario: Connect after provisioning

- **WHEN** an operator supplies the builder address and matching trusted host key file
- **THEN** the command uses the cloud-init account and dev certificate
- **AND** an unknown host key prevents login

### Requirement: Rental build prerequisites

The operator SHALL be able to install the Linux build tools and QEMU
libraries on the rental without targeting either permanent development host.

#### Scenario: Prepare the rental

- **WHEN** the operator runs the builder playbook against a verified address
- **THEN** the guest receives the missing Fedora packages for the build
- **AND** a second run with the prerequisites present skips installation

#### Scenario: Install Android tools on a new builder

- **WHEN** the builder lacks the repository Android packages
- **THEN** the builder runs the shared installer with the repository package list
- **AND** the installed SDK and selected NDK are available to the build user
- **AND** a second run skips the package download
