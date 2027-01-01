## Why

Build NixOS flakes with the host's Nix installation. Silverblue needs
the Fedora rootless packages because its immutable root lacks a
top-level Nix store.

## What Changes

Install Nix and its legacy command names on dev1 with RPM-OSTree.
Use a dedicated Ansible tag for Nix-only reconciliation. Leave
activation to the normal boot cycle.

## Capabilities

### New Capabilities

- `nix-installation` provides the Nix CLI on the development workstation.

## Impact

Only dev1 requests these packages. The runner, Bazel toolchains and
system services stay unchanged.
