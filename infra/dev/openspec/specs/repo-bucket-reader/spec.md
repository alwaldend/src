# repo-bucket-reader Specification

## Purpose

Each development host gives its build account a private rclone configuration
for read-only access to the repository bucket.

## Requirements

### Requirement: Provision a read-only bucket remote

Ansible SHALL install a private rclone configuration for the managed build
account on each host.

#### Scenario: Reconcile a host

- **WHEN** the reader key is provisioned or rotated
- **THEN** only root and the build account can read the installed configuration
- **AND** no writer key is needed
