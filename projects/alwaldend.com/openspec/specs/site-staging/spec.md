# site-staging Specification

## Purpose

Describe the independent staging render, its GitHub Pages copy and the project
index shared with production.

## Requirements

### Requirement: Render an independent staging build

The site SHALL render the same packaged source for staging and production
with separate base URLs. Publishing the staging Pages copy SHALL leave the
production site and its publication branch unchanged.

#### Scenario: Render the staging candidate

- **WHEN** the staging site target is built
- **THEN** it uses `https://www-staging.alwaldend.com` as its base URL
- **AND** the release build continues to use `https://alwaldend.com`

#### Scenario: Publish the staging Pages copy

- **WHEN** the staging Pages deployment command runs
- **THEN** it publishes the staging render and staging CNAME to the staging repository's `pages` branch
- **AND** the staging repository keeps its separate default branch

### Requirement: Present the project index on the documentation axis

The projects index SHALL use a centered documentation column without
either sidebar. It SHALL show each landing's title, description and creation
date and link declared statuses and tags to their taxonomy pages.

#### Scenario: Browse the project index

- **WHEN** a reader opens `/projects/`
- **THEN** the index shows landings in descending creation-date order
- **AND** each status or tag links to its corresponding taxonomy page
- **AND** neither the section sidebar nor the table of contents appears
