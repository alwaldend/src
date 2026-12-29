# desktop-apps Specification

## Purpose

Make Kubernetes applications discoverable and launchable from a GNOME desktop.

## Requirements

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
- **AND** the helper preserves a running browser even when the Job controller has yet to report it ready

#### Scenario: Reopen Firefox during shutdown

- **WHEN** Firefox exits and the first Job status read on reactivation still reports the previous launch as running
- **THEN** the helper rechecks the Job and uses its pod’s container state if the Job still looks active
- **AND** a reported exit leads to another launch attempt after cleanup
- **AND** concurrent activations still share one replacement Job

### Requirement: Guest-local Firefox profile

Firefox SHALL keep one profile for the lifetime of the disposable guest.

#### Scenario: Relaunch in the same VM

- **WHEN** a user closes Firefox or its pod is replaced and starts it again
- **THEN** the browser reopens its existing profile
- **AND** shutting down the VM discards the profile with its disk

### Requirement: Inspect a live desktop

The launcher SHALL provide a kubectl target bound to the connected guest.

#### Scenario: No ready guest

- **WHEN** a developer invokes the target before a session is ready
- **THEN** it fails without using the host's default cluster

#### Scenario: Populate an empty catalog

- **WHEN** the developer starts the guest without applications
- **THEN** GNOME starts without Firefox in the catalog
- **AND** applying the development manifests adds its template and launcher without starting the browser or replacing GNOME
- **AND** the client can distinguish available applications from running pods
