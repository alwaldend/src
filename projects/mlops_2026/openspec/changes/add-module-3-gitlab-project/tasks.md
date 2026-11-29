## Implementation

- [x] 1.1 Declare and document the project and branch protection.
- [x] 1.2 Validate the Terraform and OpenSpec configuration.

On 2026-11-29 the scoped apply created empty internal project 891 with the
configured CI path. GitLab rejected the Reporter share. The deployment
account has no membership in the requested group, and GitLab excludes the
group from the project's invite targets. A separate scoped apply created
the `master` protection while the repository was empty. The follow-up plan
proposed only the pending Reporter share.

A follow-up apply granted Reporter to the four active group Maintainers
and one active Owner. The GitLab API confirmed that exact membership set,
and the follow-up Terraform plan found no changes.

## Push mirror credential

- [x] Declare the project-scoped token and its exact Vault handoff.
- [x] Apply the bootstrap and verify the issued token metadata.

On 2026-11-29 the AppRole apply granted create and read on the dedicated
Vault record. The GitLab token endpoint required an explicit expiration
date. The project apply stored the token in Vault, and GitLab reported one
active Maintainer mirror token with only `write_repository` scope and
expiration on 2027-05-28 UTC.

- [x] Replace the credential bootstrap with native GitLab and Vault resources.
- [x] Apply and verify state-only adoption of the existing credential, then remove the migration declarations.

The provider-only migration imported the existing GitLab token and Vault
record and removed the old bootstrap from state. The reviewed apply
reported two imports and zero additions, changes, or deletions.

- [x] Recreate the project token and verify the direct Vault handoff.

The replacement apply created a new Maintainer token with only
`write_repository` scope and wrote it to Vault. The Vault provider also
required update access to the same record's metadata endpoint. After the
mirror was recreated with the replacement, Terraform revoked the old token.
The GitLab API verified the replacement was active and the previous token
was revoked.

## S3 CI/CD variables

- [x] Declare the Vault-backed S3 variables with masking and protected scope.
- [x] Apply the variables and verify their metadata on the Module 3 project.

The GitLab API confirmed five masked, hidden, and protected environment
variables with the AWS names. A follow-up Terraform plan reported no changes.
