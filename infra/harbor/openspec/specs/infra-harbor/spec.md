# Harbor infrastructure specification

## Purpose

Describe the Harbor Vault AppRole and DNS roots. This specification covers
checked-in definitions.

## Requirements

### Requirement: Harbor AppRole and DNS ownership

Harbor SHALL own its existing Vault AppRoles and DNS Terraform roots. The
DNS root SHALL continue to authenticate as `src_infra_harbor` and use its
existing backend and record declarations.

#### Scenario: Inspect retained infrastructure

- **WHEN** a maintainer inspects the Harbor source packages
- **THEN** the AppRole and DNS roots are available independently
- **AND** Harbor deployment and registry configuration packages are absent
