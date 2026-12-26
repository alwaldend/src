## Why

Module 3 needs an internal repository on the course GitLab instance.

## What Changes

- Declare the project, its CI configuration path, and its default branch protection.
- Create an empty repository for a later initial push.
- Use internal visibility for signed-in course users to read the repository.
- Grant Reporter access to active Maintainers and Owners of `mlops-yandex-practicum`.
- Issue a project-scoped GitLab credential for the Forgejo push mirror.
- Supply the course pipeline's S3 settings and credentials from Vault.
- Add GitLab jobs for lint, test, train, and deploy. Run Flake8, Black, and Ruff in lint.
- Limit pipeline creation to changes under the Module 3 directory.

## Capabilities

### New Capabilities

- `module-3-gitlab-project` provides the course repository and its access settings.

### Modified Capabilities

## Impact

The course GitLab Terraform root manages the repository through its existing token.
