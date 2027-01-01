# nix-installation Specification

## Purpose

Provide the host Nix CLI on dev1 for flake builds.

## Requirements

### Requirement: Nix on the development workstation

The development playbook SHALL request the Fedora rootless Nix CLI and
legacy command package only on dev1.

#### Scenario: Reconcile Nix separately

- **WHEN** an operator selects the `nix` tag on dev1
- **THEN** RPM-OSTree requests `nix-core` and `nix-legacy`
- **AND** the task leaves the running deployment and reboot policy unchanged
- **AND** repeating the selection keeps the same package requests
