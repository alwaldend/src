# module-3-gitlab-project Specification

## Purpose

Provide an internal GitLab repository for the Module 3 course work.

## Requirements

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

### Requirement: Module 3 push mirror credential

The GitLab Terraform root SHALL issue a Maintainer project access token
with only `write_repository` scope for Forgejo. The token and GitLab clone
URL SHALL be handed off through Vault without exposing them in plan output.

#### Scenario: Recreate the mirror credential

- **WHEN** the GitLab token resource is explicitly replaced
- **THEN** Terraform issues a replacement and writes it to the existing Forgejo Vault record

### Requirement: Module 3 S3 variables

Terraform SHALL map the S3 endpoint, region, bucket and credential pair from
the project Vault record to sensitive GitLab CI/CD environment variables.

#### Scenario: Supply S3 configuration to a protected pipeline

- **WHEN** GitLab runs jobs for a protected ref on the Module 3 project
- **THEN** the S3 variables are available as literal environment values
- **AND** GitLab masks the values in job logs and hides them in the CI/CD settings UI

### Requirement: Module 3 CI pipeline

The pipeline SHALL define `lint`, `test`, `build`, `train`, and `deploy` in one
`jobs` stage with explicit dependencies. The workflow SHALL create pipelines
for merge requests and branch pushes without an open merge request only when
the applicable diff includes a path under `projects/mlops_2026/module_3/`.

#### Scenario: Invoke a CI job

- **WHEN** GitLab runs one of the five jobs
- **THEN** the shared job template invokes the `module-3-ci` console entry point in the locked uv environment with the GitLab job name

#### Scenario: Check Python sources

- **WHEN** the entry point runs the `lint` job
- **THEN** it runs Flake8, Black, and Ruff concurrently without modifying the checked files
- **AND** it returns a failing status if any check fails

#### Scenario: Run tests and build the source archive

- **WHEN** lint succeeds
- **THEN** test and build can run in parallel
- **AND** build publishes the source archive as a pipeline artifact

#### Scenario: Train and offer deployment on protected branches

- **WHEN** both test and build succeed on a protected branch
- **THEN** train runs and a successful training job makes manual deployment available
- **AND** deploy uses the source archive from the same pipeline
- **AND** the pipeline can complete without a manual deployment

#### Scenario: Limit training and deployment to protected branches

- **WHEN** GitLab runs a merge request pipeline or a pipeline on an unprotected branch
- **THEN** neither train nor deploy is included

#### Scenario: Suppress a duplicate branch pipeline

- **WHEN** a push updates a branch with an open merge request whose diff includes a Module 3 path
- **THEN** GitLab creates the merge request pipeline and skips the branch pipeline

#### Scenario: Skip changes outside Module 3

- **WHEN** a merge request or branch push changes only paths outside Module 3
- **THEN** GitLab skips the Module 3 pipeline

#### Scenario: Compare a new branch with the default branch

- **WHEN** a new branch is pushed without an open merge request
- **THEN** GitLab uses the diff against the default branch to decide whether to create the pipeline
