## ADDED Requirements

### Requirement: Separate selection drafts

Open Spellcheck SHALL open a new task for each selection. The app SHALL request
Spellcheck before Open Spellcheck in Android selection results.

#### Scenario: Open a second selection

- **WHEN** the user opens another selection
- **THEN** the source and both drafts remain in separate tasks

#### Scenario: Resolve selection actions

- **WHEN** Android returns the app's selection actions in declared order
- **THEN** Spellcheck precedes Open Spellcheck
