# staging-nanos Specification

## Purpose

The staging Nanos guest keeps ACME state across image updates, and the website
project owns routing for both environments.

## Requirements

### Requirement: Staging HTTPS guest

The staging guest SHALL serve the staging render with persistent ACME storage independent of its boot image.

#### Scenario: Replace the staging image

- **WHEN** a new staging boot image is selected
- **THEN** the guest retains its ACME disk and serves staging links without changing production

### Requirement: Website DNS ownership

The website SHALL own the public apex routing and `www` records and both views of
`www-staging`. DC1 clients SHALL follow public production records. The local
staging record SHALL use the website's dedicated RouterOS login. The email
project SHALL own mail and mail-related verification records.

#### Scenario: Retire the Pages hostname

- **WHEN** the website reconciles after the Pages address pair is removed
- **THEN** production and staging answers remain unchanged and no Pages addresses are recreated
