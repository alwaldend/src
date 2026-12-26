## ADDED Requirements

### Requirement: Review after source repair

The book command SHALL support incremental review of explicitly local source repairs and retain original drafting measurements separately from current review authority.

#### Scenario: An aligned local correction

- **WHEN** an operator identifies a local repair with verifiable coverage and unchanged alignment, headings, metadata and pins
- **THEN** the reviewer can inspect changed source and target blocks with neighbors and continue unread blocks without repeating confirmed unchanged passages
- **AND** fresh validation and independent approval of the exact pair remain mandatory

#### Scenario: Uncertain or wider changes

- **WHEN** changes may affect broader meaning, alignment has changed or confirmation cannot be verified
- **THEN** the workflow supports a full reread without carrying prior approval forward

#### Scenario: Drafting history

- **WHEN** an operator repairs a frozen source after measured drafting
- **THEN** statistics retain the original drafting ranges and durations separately from subsequent work without treating them as review evidence

#### Scenario: An independent check finds a late issue

- **WHEN** a reviewer explicitly reopens an approved but unpublished pair with a matching fingerprint and numbered findings
- **THEN** publication is blocked while the translator corrects that revision and the reviewer inspects the changes and approves again
- **AND** an invalid or stale request leaves the original approval intact
