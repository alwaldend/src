## Why

The MLOps course needs a Terraform root for its managed GitLab instance.

## What Changes

- Add a Bazel-packaged GitLab Terraform root with dedicated Vault state and credentials.
- Declare the AppRole in the course project using Vault's administrative configuration.
- Document the token write and plan commands.
- Grant the course AppRole read access to Forgejo's public signing-key entry.
- Enroll the Vault bot and Forgejo instance SSH keys for their approved scopes.

## Capabilities

### New Capabilities

- `gitlab-terraform` configures Terraform for the course GitLab instance.

### Modified Capabilities

## Impact

The course project owns its Vault AppRole and reuses the pinned GitLab provider.
