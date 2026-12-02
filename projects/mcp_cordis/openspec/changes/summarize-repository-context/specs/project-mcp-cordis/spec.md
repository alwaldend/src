## ADDED Requirements

### Requirement: Reuse checked repository context

The context handler SHALL report the nearest ancestor README and OpenSpec configuration and omit previously received policy content only when the caller identifies its current digest at the same path.

#### Scenario: An agent resumes in a component

- **WHEN** a caller supplies the digest of a complete root instruction and selects a component with new local instructions
- **THEN** the handler identifies the unchanged root and returns the local instructions and nearest observed documentation paths.

#### Scenario: Git LFS cannot write its temporary file

- **WHEN** Git status fails because the LFS filter cannot write in the repository’s LFS temporary directory
- **THEN** the result preserves the failed status and supplies a recovery action for that checkout.
