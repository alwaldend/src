## ADDED Requirements

### Requirement: Repair bare-metal Vault time synchronization independently

The packaged Vault Ansible workflow SHALL offer an entry point for Chrony configuration, activation, and synchronization checks on bare-metal hosts that verifies Vault process continuity.

#### Scenario: Repair the running Vault host's time synchronization

- **WHEN** an operator applies the NTP play to the bare-metal Vault host
- **THEN** Chrony synchronizes using an available time source
- **AND** the play does not reload, restart, or otherwise operate on the Vault service
