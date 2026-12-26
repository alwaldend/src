# vastai-identity Specification

## Purpose

Scope Vast.ai infrastructure access to a dedicated identity and its named operator.

## Requirements

### Requirement: Scoped Vast.ai AppRole

The component-owned Vault Terraform root in `infra/vastai/approle` SHALL
declare `src_infra_vastai` through the shared AppRole module. It SHALL use
the existing secrets mount and AppRole backend, include `simeonwarren` as
an operator, disable the optional Yandex Cloud policy and remain outside
the general infrastructure AppRole group.

#### Scenario: Inspect the identity

- **WHEN** an operator reviews the Vast.ai AppRole configuration
- **THEN** the account credentials and Terraform state use its own KV namespace
- **AND** the shared Vault root grants it no general infrastructure membership
