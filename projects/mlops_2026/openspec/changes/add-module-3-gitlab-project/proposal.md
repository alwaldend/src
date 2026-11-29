## Why

Module 3 needs an internal repository on the course GitLab instance.

## What Changes

- Declare the project, its CI configuration path, and its default branch protection.
- Import repository history from `alwaldend/src` on GitHub.
- Use internal visibility for signed-in course users to read the repository.
- Share the project with the `mlops-yandex-practicum` group at Reporter.

## Capabilities

### New Capabilities

- `module-3-gitlab-project` provides the course repository and its access settings.

### Modified Capabilities

## Impact

The course GitLab Terraform root manages the repository through its existing token.
