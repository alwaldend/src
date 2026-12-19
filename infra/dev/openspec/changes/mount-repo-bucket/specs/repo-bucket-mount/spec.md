## Purpose

Provide stable filesystem access to private build inputs.

## ADDED Requirements

### Requirement: Persistent read-only host mount

Both host plays SHALL enable a service mounting the entire repository
bucket read-only at `/srv/repo-bucket` with access limited to the managed
build account and root.

#### Scenario: Start after a reboot

- **WHEN** either host starts with its provisioned credential
- **THEN** the mount is available without an interactive login
- **AND** the service signals readiness after mounting

#### Scenario: Reconcile a changed key

- **WHEN** the Vault reader key changes and Ansible reconciles a host
- **THEN** the encrypted credential is replaced and the service restarted
- **AND** the key is absent from unit files, build inputs and CI job variables
