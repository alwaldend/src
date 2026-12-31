## MODIFIED Requirements

### Requirement: First-run drawing on the ARM64 desktop

The experimental Zenbook USB guest SHALL draw its first-run Android
window on the EFI display while keeping app memory restrictions intact.

#### Scenario: First boot in QEMU

- **WHEN** the developer boots the ARM64 desktop with a fresh data partition and an EFI framebuffer
- **THEN** a visible Setup Wizard window finishes drawing after framework startup
- **AND** SELinux stays enforcing and the system UI avoids the SwiftShader crash loop
- **AND** the test captures the firmware display independently of Android and checks for the welcome screen
