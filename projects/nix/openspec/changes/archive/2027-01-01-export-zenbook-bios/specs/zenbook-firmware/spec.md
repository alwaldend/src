## ADDED Requirements

### Requirement: UX3407NA BIOS update

The flake SHALL provide the verified ASUS BIOS capsule as a separate
package for manual updates.

#### Scenario: Prepare a USB update

- **WHEN** a user builds `asus_zenbook_a14_ux3407na_bios` on x86-64 or ARM64 Linux
- **THEN** the output matches the original UX3407NA capsule from the pinned ASUS package byte for byte
- **AND** the build leaves the laptop firmware and removable media unchanged
