## ADDED Requirements

### Requirement: Disposable development desktop

GrapheneBook SHALL provide a manual Linux x86-64 launch target that uses
the desktop images, host archive and pinned Cuttlefish tools.

#### Scenario: Start a fresh guest

- **WHEN** a developer launches the desktop on a supported host
- **THEN** the guest uses host Lavapipe and Skia OpenGL
- **AND** the launcher completes device and interactive user setup without a PIN
- **AND** the developer can open Settings and use windowed apps

#### Scenario: End a session

- **WHEN** the session ends or guest preparation fails
- **THEN** the launcher releases the device and temporary state
- **AND** the build outputs, other devices and host configuration remain unchanged
