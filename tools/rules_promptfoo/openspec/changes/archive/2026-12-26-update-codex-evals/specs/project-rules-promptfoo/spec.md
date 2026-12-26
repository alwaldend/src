## ADDED Requirements

### Requirement: Check Codex provider startup offline

Ordinary tests SHALL exercise the packaged Promptfoo Codex SDK provider
with a local CLI fixture without using developer credentials or a model.

#### Scenario: Promptfoo cannot load the selected SDK

- **WHEN** the installed SDK falls outside the provider's supported versions
- **THEN** the offline provider test fails before any live evaluation is necessary
