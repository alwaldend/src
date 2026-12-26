## ADDED Requirements

### Requirement: Desktop virtual device images

GrapheneBook SHALL offer a separate Linux x86-64 build of the locked
`aosp_cf_x86_64_desktop-trunk_staging-userdebug` product.

#### Scenario: Request desktop images

- **WHEN** a developer builds the desktop target
- **THEN** the driver selects the Cuttlefish desktop configuration
- **AND** Bazel declares the device metadata, boot, dynamic partition, user data and verified boot images for that product
- **AND** the existing generic system and standalone kernel targets remain independent
