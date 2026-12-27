## ADDED Requirements

### Requirement: Traceable source repairs

The translation workflow SHALL retain both edition credits for replacements and surface structural differences and Traditional Chinese spelling risks for explicit inspection.

#### Scenario: Another edition supplies missing text

- **WHEN** a corrected original replaces the source URL
- **THEN** both languages retain the initial URL and the new source through validation and publication

#### Scenario: The editions differ

- **WHEN** an editor compares aligned editions
- **THEN** differences in standalone separators are reported with locations and recorded editorial decisions
- **AND** context-sensitive spelling warnings do not silently rewrite names or ambiguous usages

### Requirement: Measured sequential review

The workflow SHALL provide bounded historical usage and distinguish review effort from elapsed translation and delivery time.

#### Scenario: Recurring terms need context

- **WHEN** the translator needs several missing terms
- **THEN** a bounded lookup can supply relevant earlier renderings together

#### Scenario: Repeated edits and delayed delivery

- **WHEN** one paragraph receives multiple edits and later work continues after approval
- **THEN** the report separates correction requests from distinct edited positions and isolates translation, final review and delivery intervals
