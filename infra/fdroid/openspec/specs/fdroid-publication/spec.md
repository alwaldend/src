# fdroid-publication Specification

## Purpose

F-Droid clients and the signing configuration use the same dedicated HTTPS
address for the signed repository.

## Requirements

### Requirement: F-Droid client repository address

The signing configuration and client setup documentation SHALL use
`https://fdroid.alwaldend.com/alwaldend/repo` for the signed repository.

#### Scenario: Add the repository from the documentation

- **WHEN** a reader follows the setup link or scans its QR code
- **THEN** the F-Droid client receives the dedicated repository URL and the repository signing fingerprint
