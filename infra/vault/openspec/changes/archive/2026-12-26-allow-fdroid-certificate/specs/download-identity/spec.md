## MODIFIED Requirements

### Requirement: Secret references and certificate automation

Checked-in declarations SHALL contain secret references only. Download
certificate automation SHALL receive role-scoped EAB access for internal Vault
HTTP-01 certificates. The role SHALL permit only `alwaldend.com`,
`download.alwaldend.com`, `fdroid.alwaldend.com`, and `www.alwaldend.com`, without subdomain or client
certificate permissions. Public Let's Encrypt HTTP-01 SHALL require no DNS
challenge credential. Adding this
identity SHALL NOT broaden unrelated identities' policies.

#### Scenario: Review the source change

- **WHEN** the role and its policy declarations are inspected
- **THEN** they name Vault paths and permissions without embedding credential values
- **AND** unrelated identity permissions remain unchanged
