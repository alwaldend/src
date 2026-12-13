## MODIFIED Requirements

### Requirement: One declaration file owns each DNS name

The linter SHALL require one source file per canonical name across all views.
At the zone apex it SHALL group A, AAAA and CNAME together and allow one
other file to own all remaining types. Diagnostics SHALL identify both files.

#### Scenario: Website and mail share the apex

- **WHEN** a website owns apex routing and shared DNS owns apex MX and TXT
- **THEN** lint accepts both owners

#### Scenario: Routing split across views

- **WHEN** different files own the public apex alias and DC1 apex addresses
- **THEN** lint fails and identifies both files

#### Scenario: One file manages multiple records for a name

- **WHEN** one file declares several values, types or views for a name
- **THEN** ownership lint accepts the sole source

#### Scenario: Different files split a name across types or views

- **WHEN** one file declares an A record and another an AAAA record or a
  different view for the same name
- **THEN** lint fails and identifies both source files
