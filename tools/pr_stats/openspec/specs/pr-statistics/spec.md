# pr-statistics Specification

## Purpose

Report weekly pull request activity across supported forges.

## Requirements

### Requirement: Read forge pull requests

The command SHALL read all pages of open and closed pull requests from a
specified Forgejo or GitHub repository.

#### Scenario: An older pull request merges during the window

- **WHEN** a pull request was opened before the window and merged during it
- **THEN** the report includes its merge in the correct week

#### Scenario: A forge request fails

- **WHEN** any page cannot be fetched or decoded
- **THEN** the command exits unsuccessfully before writing a report

### Requirement: Report weekly pull request activity

The command SHALL render a standalone HTML report using the shared site theme.
It SHALL show opened, merged, and closed-without-merge counts by UTC week,
week-over-week differences, and median elapsed time to merge.

#### Scenario: Activity crosses a week boundary

- **WHEN** a pull request opens in one week and merges in the next week
- **THEN** the two events appear in their respective Monday-to-Monday UTC buckets

#### Scenario: A week has no events

- **WHEN** a completed week contains no pull request activity
- **THEN** the report retains the week and shows zero counts

#### Scenario: The report is generated during an incomplete week

- **WHEN** the report cutoff falls within a UTC week
- **THEN** the report includes that week through the cutoff and labels it partial
- **AND** its summary compares the same elapsed portion of the previous week

#### Scenario: A reader opens the standalone report

- **WHEN** a reader opens the report
- **THEN** it uses the shared dark palette by default
- **AND** its theme switch can change between the dark and light palettes
