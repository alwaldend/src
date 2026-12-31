## ADDED Requirements

### Requirement: Kernel release lock

GrapheneBook SHALL derive its kernel source revision from a checked-in Repo
lock generated from the matching GrapheneOS kernel release manifest.

#### Scenario: Refresh the kernel source

- **WHEN** a developer updates the kernel lock
- **THEN** it contains only the common kernel project with its full commit ID
- **AND** the Android platform lock remains unchanged
