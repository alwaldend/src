## Purpose

Provide an independent Terraform root for managing the course GitLab instance.

## ADDED Requirements

### Requirement: Course GitLab Terraform root

The MLOps project SHALL expose Bazel Terraform commands for
`mlops-rc.gitlab.yandexcloud.net` using dedicated Vault-backed state and credentials.

#### Scenario: An operator supplies a GitLab credential

- **WHEN** an authorized operator runs the documented token write command
- **THEN** Vault stores the token for this root and the Terraform wrapper supplies it to the GitLab provider

### Requirement: Project-owned Vault AppRole

The MLOps project SHALL declare its dedicated GitLab AppRole in a separate
Terraform root that authenticates with the shared Vault admin configuration.

#### Scenario: An administrator provisions the AppRole

- **WHEN** the administrator applies the project AppRole root with the shared Vault prerequisites present
- **THEN** the role grants access to the course GitLab credential and state through its dedicated KV subtree

### Requirement: Account SSH keys

Terraform SHALL enroll the Vault `simeonwarrenbot` key for authentication and signing
and the Forgejo instance key for signing only on the account identified by the token.

#### Scenario: An operator applies the GitLab Terraform root

- **WHEN** the GitLab token permits SSH key enrollment
- **THEN** GitLab reports the two configured public keys with their requested scopes

### Requirement: Read-only Forgejo signing key

The AppRole root SHALL grant the GitLab AppRole read access to the public
SSH signing key entry published by Forgejo setup.

#### Scenario: The GitLab root loads the Forgejo key

- **WHEN** Forgejo has published the public key and the read grant is applied
- **THEN** the GitLab AppRole reads it from the dedicated entry with read-only access
