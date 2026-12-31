## Purpose

Provide temporary x86-64 compute for manual Android builds independently of the workstation and CI.

## ADDED Requirements

### Requirement: Explicit rental and manual teardown

A dedicated Terraform root SHALL default to zero resources. Enabling it SHALL
request exactly one preemptible AMD Zen 4 VM with 288 vCPUs at 100%, 576 GiB
RAM and a single auto-deleting 1 TiB network SSD. It SHALL preserve the existing
hosts, inventory and CI configuration.

#### Scenario: Enable a build host

- **WHEN** the operator enables the VM and supplies an SSH source IPv4 address
- **THEN** the VM uses the shared cloud-init access policy and allows only SSH from that address
- **AND** provisioning has no regular-price fallback

#### Scenario: Reject unsafe access

- **WHEN** enabled without a valid single IPv4 address
- **THEN** planning fails before any resources can be created

#### Scenario: End a rental

- **WHEN** the operator applies the disabled configuration
- **THEN** the VM, its boot disk and dedicated network resources are removed
- **AND** a stop or preemption alone leaves the disk billable until teardown
