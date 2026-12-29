# gnome-session Specification

## Purpose

Run a single interactive GNOME desktop in the local Kubernetes development guest.

## Requirements

### Requirement: Local GNOME session

The development Kustomization SHALL run one trusted GNOME desktop
using a locally built image, the guest display and the guest input devices.

#### Scenario: Start a desktop

- **WHEN** a connected QEMU guest applies the development manifests
- **THEN** it starts a single non-root GNOME session on the virtual monitor
- **AND** keyboard input can change what appears on screen

#### Scenario: Reapply the desktop

- **WHEN** the developer applies the same development manifests again
- **THEN** the guest keeps one desktop and uses the selected local image

#### Scenario: Shut down or isolate

- **WHEN** the connected guest stops
- **THEN** the launcher stops serving its local image
- **AND** an isolated Talos launch requires no desktop deployment
