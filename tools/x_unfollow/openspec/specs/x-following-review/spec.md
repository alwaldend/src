# x-following-review Specification

## Purpose

The X following tool reviews accounts against a local report, preserves mutual
follows and verifies each user-initiated unfollow.

## Requirements

### Requirement: Match eligible following rows against a local report

The tool SHALL read an HTML report with embedded JSON or a JSON report from a user-selected file. It SHALL match string account IDs in the signed-in account's Following list, applying the configured maximum interaction count and preserving mutual follows.

#### Scenario: Review candidates without modifying follows

- **WHEN** the user imports a valid report and requests a review
- **THEN** the tool locates matching rows without submitting an unfollow

### Requirement: Run paced and verified unfollows

The tool SHALL submit unfollows through verified X dialogs only after the user starts a run. It SHALL process one account at a time, wait at least one minute after a rate limit before retrying, and halt when the account, dialog, list, or result cannot be verified.

#### Scenario: A rate-limited request

- **WHEN** X rate-limits an unfollow
- **THEN** the tool waits at least one minute and verifies the row again before attempting another unfollow

#### Scenario: A change of profile

- **WHEN** the signed-in profile or Following page changes before confirmation
- **THEN** the tool leaves the confirmation unsubmitted and stops the run
