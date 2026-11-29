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
