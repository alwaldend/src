## Purpose

Make Kubernetes applications discoverable and launchable from a GNOME desktop.

## ADDED Requirements

### Requirement: Desktop integration

The GNOME session SHALL include Settings and maintain application entries
for labeled templates in the desktop namespace.

#### Scenario: Refresh the catalog

- **WHEN** a labeled Firefox template appears or disappears
- **THEN** its launcher appears or disappears without restarting the desktop
- **AND** unrelated desktop entries remain intact

### Requirement: On-demand application windows

The helper SHALL launch Firefox in its own non-privileged pod on the
existing Wayland display only when requested.

#### Scenario: Open and close Firefox

- **WHEN** the user launches Firefox from GNOME
- **THEN** the browser opens on the guest display without a Kubernetes token
- **AND** closing the browser lets its pod terminate without restarting it

#### Scenario: Activate the launcher twice

- **WHEN** the user launches Firefox again while it is starting or running
- **THEN** only one browser Job may use the profile
- **AND** a superseded pending launch cannot start after its replacement

### Requirement: Guest-local Firefox profile

Firefox SHALL keep one profile for the lifetime of the disposable guest.

#### Scenario: Relaunch in the same VM

- **WHEN** a user closes Firefox or its pod is replaced and starts it again
- **THEN** the browser reopens its existing profile
- **AND** shutting down the VM discards the profile with its disk
