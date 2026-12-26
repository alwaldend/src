## ADDED Requirements

### Requirement: Independent translation handoffs

The command SHALL keep approvals ordered while exposing unread later ranges, include terminology relevant to each range, summarize previously displayed findings on unchanged acceptance and report local drafting speed separately from elapsed batch time.

#### Scenario: Another draft is readable

- **WHEN** an earlier entry awaits fixes or validation and a later range is readable
- **THEN** the reviewer may checkpoint the later range while earlier approval retains priority
- **AND** a revised earlier range takes priority on the next handoff

#### Scenario: Context and timing

- **WHEN** the translator receives and submits a range
- **THEN** the handoff supplies relevant terminology and the local statistics identify the range, words and observed drafting interval separately from batch duration

#### Scenario: Accepting inspected findings

- **WHEN** validation reruns on acceptance
- **THEN** the command summarizes identical previously reported findings and displays new or changed findings
