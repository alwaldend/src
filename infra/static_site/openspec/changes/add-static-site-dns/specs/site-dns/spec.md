## Purpose

Manage authoritative DNS for the static site independently of hosting.

## ADDED Requirements

### Requirement: Delegate only the site

The project SHALL manage a public Yandex zone and two global NS records
for `static-site.alwaldend.com` without creating compute or networking.

#### Scenario: Establish DNS before hosting

- **WHEN** the zone and parent delegation are applied with default inputs
- **THEN** the two Yandex nameservers are authoritative for the site
- **AND** the apex has no A record and needs no address lookup

#### Scenario: Publish the site address later

- **WHEN** address publication is enabled and the site address exists
- **THEN** the apex A record uses that address from the component folder
