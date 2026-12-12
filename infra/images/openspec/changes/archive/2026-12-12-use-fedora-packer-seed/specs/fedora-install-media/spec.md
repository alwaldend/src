## Purpose

Make Fedora's unattended install independent of inbound access to the Packer controller's HTTP server.

## ADDED Requirements

### Requirement: Local Kickstart media

The Fedora deploy target SHALL attach a seed CD with its Kickstart file and
pass its local CD path to the installer.

#### Scenario: Controller HTTP is unreachable from the guest

- **WHEN** the XCP-ng build VM starts the Fedora installer
- **THEN** the installer can load Kickstart from its attached seed CD
