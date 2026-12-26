## ADDED Requirements

### Requirement: Owner-local work listing

The repository launcher SHALL list active change directories for the selected owner, show checked and remaining tasks, and point to local records for resumption. It SHALL report acceptance as unverified.

#### Scenario: Resume an owner with mixed progress

- **WHEN** an agent lists work in an owner workspace containing unfinished tasks, fully checked tasks, an empty change and an archive
- **THEN** the listing distinguishes the three active task states, omits archived changes and identifies available acceptance or validation records without inferring their verdict

#### Scenario: Existing callers

- **WHEN** an agent uses an upstream command such as `list --json`
- **THEN** the pinned CLI handles the original arguments and output
