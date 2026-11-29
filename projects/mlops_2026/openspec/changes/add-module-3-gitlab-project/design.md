## Decisions

Create an empty repository in the authenticated account's namespace.
The first push establishes `master` as the default branch. Internal
visibility provides broad read access to non-external users.
GitLab Community Edition branch protection allows Maintainers to push and merge
into `master` and disables force pushes. Set the custom CI configuration path
relative to the repository root.

Read the course group's effective membership by full path. Grant direct
Reporter membership only to active Maintainers and Owners.

Manage the mirror credential with the native GitLab and Vault providers.
The project AppRole has access to the exact Vault handoff path. The token
uses the Maintainer role required by the branch rule and only the
`write_repository` scope. The administrators who can read the state can
issue equivalent tokens. The Vault provider uses a write-only handoff.

Create the replacement token through the GitLab provider before revoking the
previous token. Write each new token to the existing Vault path using the
token ID as the write version. Recreate the Forgejo mirror after the write.

Map the project AppRole's Module 3 S3 record to project-level GitLab CI/CD
environment variables. Mask and hide all five values, make them available to
protected refs, and disable expansion. Terraform treats the values as
sensitive and keeps its state in the existing administrator-only backend.

The Module 3 GitLab configuration uses a shared job template with a pinned
Python image that includes uv. Each runnable job inherits the template and
declares its stage. In the Module 3 directory, `uv run --locked module-3-ci`
installs and runs the console entry point with GitLab's job name. The project
uses the 0.13 series of the build backend bundled with the runner's uv release.
The lint job runs Flake8, Black, and Ruff concurrently on the Module 3
directory. Each command discovers its own files. A failed check fails the
job. The console entry point dispatches each job to its own function and
sets up Python logging for job status and checker output. The test, train,
and deploy functions report their placeholders. The Module 3 `uv.lock`
pins course application dependencies and development tools. Regenerate it with
`bazel run //projects/mlops_2026/module_3:uv_lock.update`.

Filter pipeline creation with a shared Module 3 path in `workflow: rules`.
Use GitLab's normal change comparison for merge requests and existing branch
pushes. Compare new branches against the default branch because they have no
previous branch tip. Keep the branch pipeline suppressed when a merge request
is open.
