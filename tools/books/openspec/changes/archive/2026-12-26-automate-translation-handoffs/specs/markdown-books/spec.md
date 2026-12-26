## ADDED Requirements

### Requirement: Coordinated book translation

The book command SHALL support local work by a sequential translator and an independent reviewer without a third worker running routine validation.

#### Scenario: An entry becomes reviewable

- **WHEN** a reviewer has read a complete submitted revision
- **THEN** the reviewer can see the exact pair's metadata, current validation findings and approval identity in one handoff
- **AND** no finding is silently accepted and no publication is possible without explicit approval of the current pair

#### Scenario: The reviewer continues

- **WHEN** a reviewer checkpoints, requests changes or approves a revision in the combined workflow
- **THEN** the command offers the next available work, prioritizing earlier revisions
- **AND** outdated decisions cannot approve changed text or new findings

#### Scenario: The translator resumes

- **WHEN** an earlier chapter needs a correction while the translator has an active range
- **THEN** correction-only calls can preserve the active range without replaying it
- **AND** recovery can retrieve that range, current continuity and relevant advance terminology

#### Scenario: Routine staging and verification

- **WHEN** the operator prepares reviewed originals or checks stored pairs as a group
- **THEN** the command verifies pinned inputs, protects existing work and reports incomplete or changed receipts
- **AND** staging does not publish or grant approval
