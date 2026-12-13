## ADDED Requirements

### Requirement: Document cognitive objectivity principles

The root `AGENTS.md` SHALL require independent assessment of leading questions
and direct correction of flawed premises. That guide SHALL remain canonical;
the supporting research link SHALL be retained in agent-system documentation
outside `AGENTS.md`.

#### Scenario: Read the repository operating policy

- **WHEN** an agent reads the root guide
- **THEN** it finds guidance on leading questions,
  independent premise verification, and direct rebuttals

#### Scenario: Locate supporting research

- **WHEN** a reader opens `tools/agents/README.md`
- **THEN** the supplied Anthropic research link is available as an external
  reference without embedding it in `AGENTS.md`
