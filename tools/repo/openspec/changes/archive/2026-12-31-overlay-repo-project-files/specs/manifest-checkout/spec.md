## ADDED Requirements

### Requirement: Verified file overlays

A Repo checkout SHALL verify the integrity of overlay files before applying
local patches and include their paths and digests in the checkout identity.

#### Scenario: Apply a backport

- **WHEN** a caller supplies a file from another revision for a locked project
- **THEN** local patches operate on the downloaded file
- **AND** the upstream lock remains unchanged

#### Scenario: Invalid overlay

- **WHEN** a file lies outside the selected project or its digest is wrong
- **THEN** checkout fails
