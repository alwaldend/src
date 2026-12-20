## ADDED Requirements

### Requirement: Visible creation dates and project links

The site SHALL show the same creation date for each published project or
infrastructure entry on the homepage, its index, landing page and documentation.
Project landing pages SHALL link to the source directory and documentation.

#### Scenario: Follow a project

- **WHEN** a visitor follows a project from its index to its landing and docs
- **THEN** each view shows the homepage creation date
- **AND** the landing links to that project's source directory and docs

#### Scenario: Follow infrastructure

- **WHEN** a visitor opens an Infra entry from the homepage or index
- **THEN** its documentation shows the same date and links to its source

#### Scenario: Read documentation without a landing

- **WHEN** a project has documentation but no landing
- **THEN** its docs index entry and documentation page show the README creation date
- **AND** a published landing takes precedence once present
