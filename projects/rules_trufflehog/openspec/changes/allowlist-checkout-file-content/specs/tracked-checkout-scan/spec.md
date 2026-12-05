## ADDED Requirements

### Requirement: Approve an exact checked-out file finding

The checkout scan SHALL accept an optional policy entry using a full
lowercase SHA-256 file digest in place of its commit ID. All of the detector,
repository-relative path, line, and complete file digest SHALL match.

#### Scenario: An unrelated commit leaves the reviewed file intact

- **WHEN** a checkout finding matches a reviewed file digest and all other coordinates
- **THEN** the scan reports the finding as suppressed

#### Scenario: The reviewed file changes

- **WHEN** a checkout finding has the same detector, path, and line but the file digest changes
- **THEN** the file-bound approval does not suppress the finding

#### Scenario: A history scan sees the same finding

- **WHEN** the Git history scan finds a match with only a checkout approval
- **THEN** the checkout approval does not suppress the historical finding
