## ADDED Requirements

### Requirement: Follow public website routing

DC1 DNS SHALL leave the website apex and its www alias to public resolution.

#### Scenario: A local client opens the website

- **WHEN** a DC1 client resolves the apex or www after cache expiry
- **THEN** the resolver returns the public website destination without a local website override
