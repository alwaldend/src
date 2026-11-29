## Purpose

Provide an internal GitLab repository for the Module 3 course work.

## ADDED Requirements

### Requirement: Module 3 repository settings

Terraform SHALL configure an internal project named `module_3` with
`projects/mlops_2026/module_3/.gitlab-ci.yaml` as its CI configuration path.
The project SHALL start empty and use `master` as the intended default branch
when its contents are pushed.

#### Scenario: Read and protect the course repository

- **WHEN** the project is provisioned
- **THEN** authenticated non-external users can clone it, and only Maintainers or higher can push or merge into its default branch with force pushes disabled

#### Scenario: Grant access to course group maintainers and owners

- **WHEN** an active `mlops-yandex-practicum` member has the Maintainer or Owner role
- **THEN** Terraform grants that member direct Reporter access to the project
