## ADDED Requirements

### Requirement: Persistent read-only rclone mounts

The role SHALL install the pinned client and enable a systemd service for
the supplied remote, mount point and local account.

#### Scenario: Provision a mount

- **WHEN** the caller supplies the configuration and mount settings
- **THEN** the service mounts read-only with access limited to the selected user and root
- **AND** the service unit contains no remote credentials

#### Scenario: Rotate a credential

- **WHEN** the supplied configuration changes
- **THEN** the role replaces the host-encrypted credential and restarts the service
- **AND** unchanged credentials do not cause a restart

#### Scenario: Reject conflicting mounts

- **WHEN** another source already occupies the mount point
- **THEN** the role fails before installing the service
