# printers-access Specification

## Purpose

Scope printer infrastructure access to the printer project's DNS and RouterOS records.

## Requirements

### Requirement: Printer credential access

Vault SHALL give the printers AppRole read access to the global DNS
credential and its own MikroTik login via its standard AppRole shared-read
policy. The printers AppRole SHALL remain outside the general infrastructure
group and receive no access to the ingress administrator credential.

#### Scenario: Inspect declared ownership

- **WHEN** Vault reconciles the MikroTik API writer group
- **THEN** the printers AppRole is a direct member
- **AND** its grants permit reads of its own login without sharing the website login
