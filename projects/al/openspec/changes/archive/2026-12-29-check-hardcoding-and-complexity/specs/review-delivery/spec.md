## MODIFIED Requirements

### Requirement: Simplification review for each delivery

Each local delivery review, including any independent review, SHALL check the
complete candidate for hardcoded settings and unnecessary complexity. Reviewers
SHALL trace values that vary across supported uses to their authoritative source
and look for simpler ways to meet the requirements. The caller SHALL correct
in-scope defects, preserve required behavior and compatibility, and record the
outcome of both checks in the existing review evidence.

#### Scenario: A candidate duplicates existing functionality

- **WHEN** an existing tool can satisfy the same requirements
- **THEN** the reviewer checks whether the candidate can reuse it
- **AND** the delivery evidence records the disposition

#### Scenario: A default masks an ignored setting

- **WHEN** a caller always uses the default even though its configuration accepts other values
- **THEN** the reviewer identifies a supported value that exposes the problem and traces the caller to the setting
- **AND** the reviewer preserves constants required by the protocol
