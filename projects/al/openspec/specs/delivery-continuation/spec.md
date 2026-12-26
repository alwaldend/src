# delivery-continuation Specification

## Purpose

Retain publication evidence and verify Forgejo branch and pull request state without repeating remote mutations.

## Requirements

### Requirement: Retain publication evidence

When final verification fails after push and PR synchronization, the command SHALL retain the known head, tree, remote head, and PR identity in a structured report. It MUST mark verification incomplete and preserve verification-only continuation without repeating publication.

#### Scenario: Concurrent review update

- **WHEN** review inventory changes during final verification
- **THEN** the command reports `publication_verification_pending`, the known PR and candidate, and an error
- **AND** continuation verifies without pushing or rerunning checks

### Requirement: Inspect a Forgejo publication

AL SHALL inspect the selected same-repository Forgejo remote using bounded read-only requests. The report SHALL identify the local and remote heads, the existing pull request and base, and the next action. An inconclusive response MUST NOT establish that creating a pull request is appropriate.

#### Scenario: Recover after push

- **WHEN** the feature and remote branch identify the same candidate and a complete pull request query finds no previous PR for the branch
- **THEN** inspection reports that only PR creation remains in the publication sequence

#### Scenario: Verify an existing pull request

- **WHEN** the local and remote heads, open pull request head, requested base and projected title and body agree
- **THEN** the report confirms publication metadata and directs the caller to inspect review feedback

### Requirement: Check the reviewed Forgejo candidate

Opt-in publication checks SHALL fail on a changed candidate, base, lease or expected open PR. Checks SHALL keep the read-only transport and leave the default inspection report available for recovery.

#### Scenario: Check an update

- **WHEN** the remote tip matches the lease but somebody edited the open PR text
- **THEN** the pre-push check refuses the update without disclosing the text

#### Scenario: Check publication

- **WHEN** the reviewed branch and commit, current base, PR number and projected metadata agree after publication
- **THEN** the check succeeds and leaves review inspection to the caller
