## ADDED Requirements

### Requirement: PC early serial diagnostics

GrapheneBook SHALL provide an opt-in desktop disk that enables early Linux
serial output on the Q35 PC using the existing desktop build.

#### Scenario: Diagnose startup

- **WHEN** a developer attaches `:serial_disk` as NVMe using `:qemu_pc`
- **THEN** the terminal shows the early kernel console and Android first-stage diagnostics
- **AND** both boot slots contain the same development-signed image with the original kernel and rollback index
- **AND** the original desktop images and the ordinary disk remain unchanged
