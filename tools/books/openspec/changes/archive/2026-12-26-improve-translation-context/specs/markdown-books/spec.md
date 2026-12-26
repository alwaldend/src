## ADDED Requirements

### Requirement: Translation context and continuity checks

The book workflow SHALL provide source context for blind reading, limit repetitive translation examples and support checking recurring usage across a selected range.

#### Scenario: An approved source contains repairs

- **WHEN** a blind reader checks a sample
- **THEN** the reader can inspect neighboring source text from the same approval without seeing additional translations, findings or metrics
- **AND** the existing sample identity and confirmation requirements are preserved

#### Scenario: A distinctive expression recurs

- **WHEN** earlier usage competes with common conversational phrases
- **THEN** the translator receives bounded examples favoring distinctive terms and avoiding unnecessary repeats

#### Scenario: A recurring term needs correction

- **WHEN** a reader searches for an expression across selected entries
- **THEN** the reader can inspect matching aligned passages and identify each entry and paragraph
- **AND** a search cannot confirm a reading, approve a translation or change a pin
