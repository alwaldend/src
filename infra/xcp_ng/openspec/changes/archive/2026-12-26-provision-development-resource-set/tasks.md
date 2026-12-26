## 1. Provisioning prerequisite

- [x] 1.1 Declare the development resource-set inventory entry and validate Terraform, OpenSpec and semantic lint.
- [x] 1.2 Bootstrap the exact OIDC identity, apply its resource set interactively and verify non-administrator scope before secure1 creation.
- [x] 1.3 Retire the old runner resource set after its VM and Vault identity have been removed; record sanitized results.
- [x] 1.4 Verify the appliance prerequisites with native SSH askpass and separate the OIDC installation tag; deploy the invalid XO HTTPS certificate fix after the user's explicit approval.

## Archive review

Inventory maps the developer OIDC resource set to Fedora 44, local storage and
network 1. The certificate playbook checks the chain and both names.
