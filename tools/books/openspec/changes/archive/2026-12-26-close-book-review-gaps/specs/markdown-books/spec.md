## ADDED Requirements

### Requirement: Blind findings in the review queue

The workflow SHALL deliver a blind reader's numbered objections to the independent reviewer through the local queue for the displayed revision.

#### Scenario: An objection arrives during a wait

- **WHEN** a reader flags an approved sample
- **THEN** a waiting reviewer receives the finding, sampling can progress elsewhere and publication waits for resolution
- **AND** the reviewer can reopen the pair for correction or explicitly resolve the objection without giving the blind reader approval authority

#### Scenario: The approval changes

- **WHEN** the current pair or approval changes
- **THEN** the old objection cannot be applied to the new revision or confirm its sample

### Requirement: Exact translation release

The workflow SHALL preflight the complete requested group before the first writer call.

#### Scenario: A middle entry needs revalidation

- **WHEN** an earlier prefix passes batch validation but the requested range includes an unready entry or a missing required benchmark check
- **THEN** publication fails before uploading anything

#### Scenario: A retry keeps its original bounds

- **WHEN** a writer failure leaves a verified prefix pinned
- **THEN** retrying the same group finishes only the remaining entries without advancing beyond the requested end

### Requirement: Translation delay measurements

The workflow SHALL report measured context compaction time and blind handoff latency independently of drafting time.

#### Scenario: Recorded and unavailable durations

- **WHEN** a selected run contains timed compactions or resolved blind findings
- **THEN** report the observed durations with missing evidence distinguished from measured zero
