## ADDED Requirements

### Requirement: Zenbook kernel and device tree

GrapheneBook SHALL build an ARM64 kernel and a compiled device tree for the
ASUS Zenbook A14 UX3407NA using the locked GrapheneOS kernel with selected
upstream backports.

#### Scenario: Build the Zenbook artifacts

- **WHEN** a developer builds the Zenbook kernel target on Linux x86-64
- **THEN** the outputs include an EFI-capable Android kernel and a DTB for the UX3407NA
- **AND** the kernel includes the Glymur clock, pin control, interconnect and PCIe PHY drivers

#### Scenario: Reject a mismatched board

- **WHEN** the artifact check receives the generic kernel or a different device tree
- **THEN** the check fails
