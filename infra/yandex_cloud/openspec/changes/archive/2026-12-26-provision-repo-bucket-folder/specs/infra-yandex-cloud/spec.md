## ADDED Requirements

### Requirement: Provision a standalone repository bucket folder

The organization SHALL provision a folder for the repository bucket identity
independently of general AppRole group membership.

#### Scenario: Resolve storage credentials

- **WHEN** the `src_infra_repo_bucket` Vault entity exists outside the group
- **THEN** the organization includes one `src-infra-repo-bucket` folder
- **AND** the shared module stores its account credentials under
  `yandex.cloud/org1/folders/src-infra-repo-bucket`
- **AND** existing folder identities retain their module addresses
