## Purpose

Provide an internal GitLab repository for the Module 3 course work.

## ADDED Requirements

### Requirement: Module 3 repository settings

Terraform SHALL configure an internal project named `module_3` with
`projects/mlops_2026/module_3/.gitlab-ci.yaml` as its CI configuration path.
The project SHALL import `alwaldend/src` from GitHub and use its `master`
branch as the default.

#### Scenario: Read and protect the course repository

- **WHEN** the project is provisioned
- **THEN** authenticated non-external users can clone it, and only Maintainers or higher can push or merge into its default branch with force pushes disabled

#### Scenario: Share the project with course group members

- **WHEN** the project is shared with `mlops-yandex-practicum`
- **THEN** the share grants members up to Reporter access, capped by their existing group role
