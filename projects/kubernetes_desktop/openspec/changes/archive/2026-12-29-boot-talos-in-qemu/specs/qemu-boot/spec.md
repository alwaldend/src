## Purpose

Provide a repeatable local boot of the Kubernetes Desktop base image before adding a graphical session.

## ADDED Requirements

### Requirement: Local Talos disk

The project SHALL build an amd64 Talos disk from its own image definition.

#### Scenario: Build the disk

- **WHEN** a developer builds `//projects/kubernetes_desktop:disk`
- **THEN** Bazel produces a compressed raw disk using the repository's pinned Talos imager

### Requirement: Disposable QEMU boot

The QEMU target SHALL boot the project disk without cluster credentials or a pre-existing virtual machine.

#### Scenario: First boot without a display server

- **WHEN** a developer runs `//projects/kubernetes_desktop:qemu` headlessly on a supported host
- **THEN** the serial console reports maintenance mode and a healthy Talos API
- **AND** the VirtIO GPU initializes
- **AND** exiting QEMU discards guest writes and preserves the build output
