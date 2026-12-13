## ADDED Requirements

### Requirement: Staging HTTPS guest

The staging guest SHALL serve the staging render with persistent ACME storage independent of its boot image.

#### Scenario: Replace the staging image

- **WHEN** a new staging boot image is selected
- **THEN** the guest retains its ACME disk and serves staging links without changing production

### Requirement: Website DNS ownership

The website SHALL own production and staging routing in both views and use a dedicated RouterOS login. Shared DNS SHALL retain all mail and verification records.

#### Scenario: Retire the Pages hostname

- **WHEN** the website reconciles after the Pages address pair is removed
- **THEN** production and staging answers remain unchanged and no Pages addresses are recreated
