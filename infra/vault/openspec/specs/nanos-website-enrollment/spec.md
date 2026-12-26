# nanos-website-enrollment Specification

## Purpose

Vault scopes website certificate enrollment to the apex and www hostnames and
accepts keys from Go autocert.

## Requirements

### Requirement: Scope website provisioning to the dedicated hostname

Vault SHALL permit the website AppRole to request EAB for a role scoped to `alwaldend.com` and `www.alwaldend.com` and accept the certificate keys supplied by Go autocert.

#### Scenario: The Nanos guest enrolls

- **WHEN** the private Nanos website requests enrollment
- **THEN** the dedicated hostname configuration SHALL apply
