## ADDED Requirements

### Requirement: LAN ingress enrollment

Vault SHALL allow the existing ingress AppRole to enroll a LAN ingress
HTTPS certificate scoped to the instance hostname.

#### Scenario: Configure LAN ingress certificate enrollment

- **WHEN** Vault Terraform reconciles LAN ingress enrollment
- **THEN** the ingress AppRole can enroll a certificate for the LAN ingress
  hostname using its dedicated ACME directory

#### Scenario: Manage ingress enrollment independently

- **WHEN** ownership is transferred to the ingress AppRole Terraform root
- **THEN** the existing Vault identity and group IDs remain unchanged
- **AND** the central Vault root resolves those IDs by name for shared memberships
