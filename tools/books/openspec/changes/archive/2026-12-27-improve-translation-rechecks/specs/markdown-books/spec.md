## ADDED Requirements

### Requirement: Revision coverage and continuity

The workflow SHALL preserve independent blind checks after revisions, make
recurring terms available before final acceptance and distinguish editorial
rework from retries and elapsed time.

#### Scenario: An approved paragraph changes outside the original sample

- **WHEN** a corrected entry returns to blind review
- **THEN** the reader receives the reproducible sample and the changed passages without prior editorial findings
- **AND** the additional passages are distinct from the original benchmark count

#### Scenario: Alternative spellings and early terminology

- **WHEN** a glossary row names multiple source forms with an ambiguous mapping
- **THEN** the workflow identifies the row before it can silently lose coverage
- **AND** provisional mappings can inform the next handoff without changing published content

#### Scenario: Review effort changes during a run

- **WHEN** source repairs, corrections, repeated requests or compactions occur
- **THEN** the workflow preserves available revision evidence and distinguishes retries from new decisions
- **AND** the operator can compare correction rates and slow drafting ranges against the available timing evidence
