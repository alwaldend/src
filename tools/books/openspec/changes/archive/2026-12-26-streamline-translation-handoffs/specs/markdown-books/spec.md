## ADDED Requirements

### Requirement: Sequential translation chunks

The book command SHALL let a single translator submit new blocks and explicitly
correct earlier drafts in one local operation while the reviewer reads independently.

#### Scenario: Continue a chapter

- **WHEN** a translator supplies the next contiguous blocks for a staged source
- **THEN** the command saves the draft atomically and returns bounded source context, matching glossary entries and open corrections
- **AND** only a complete draft requests validation, without a second submission

#### Scenario: Correct earlier wording

- **WHEN** a translator supplies an edit for an outstanding correction
- **THEN** only the requested block or title may change and completed revisions require fresh validation and review
- **AND** stale edits and duplicate appends cannot overwrite progress

#### Scenario: Concurrent review

- **WHEN** a draft changes after the reviewer reads a range and before the reviewer checkpoints it
- **THEN** the reviewer can reconcile edits against the exact displayed prefix for the same source, title and pins
- **AND** the changed text remains unapproved until independently checked
