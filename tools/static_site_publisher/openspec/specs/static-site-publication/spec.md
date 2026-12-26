# static-site-publication Specification

## Purpose

Transfer static site artifacts without affecting unrelated sites.

## Requirements

### Requirement: Independent uploads

The publisher SHALL keep startup configuration and site files in separate
buckets and only promote a complete site release.

#### Scenario: Publish configuration

- **WHEN** an operator publishes configuration
- **THEN** the publisher copies the supplied file to the config bucket as `config.json`

#### Scenario: Publish a site

- **WHEN** an operator publishes a rendered directory for a configured hostname
- **THEN** the publisher uploads files under a fresh `sites/<host>/releases/<id>/` prefix
- **AND** it replaces only that host's `current.json` after the upload succeeds

#### Scenario: Reject an invalid or failed release

- **WHEN** the hostname is unknown, the index is missing, a symlink is present or the transfer fails
- **THEN** the previous pointer remains unchanged
