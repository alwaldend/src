## ADDED Requirements

### Requirement: Route the local site to the permanent Nanos VM

DC1 DNS SHALL resolve `alwaldend.com` and its `www` alias to the permanent website VM. Public DNS SHALL continue routing both names to Yandex.

#### Scenario: The Nanos guest enrolls

- **WHEN** the local website requests enrollment for either hostname
- **THEN** Vault SHALL resolve it to the permanent VM
