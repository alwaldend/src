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

## CI pipeline

- [x] Add the four GitLab stages and the shared Python entry point.
- [x] Validate the CI configuration and exercise each placeholder locally.

- [x] Add the workflow rules and validate the branch pipeline simulation.
- [x] Package the job entry point as `ci/__main__.py`.
- [x] Lock the course application's dependencies and local development tools.
- [x] Validate the workflow and exercise all four jobs through the uv lock.
- [x] Install the named console entry point and use it in all four GitLab jobs.
- [x] Run and verify the concurrent Flake8, Black, and Ruff checks.
- [x] Verify the job handlers, stderr logging, and directory-based lint checks.

GitLab CI Lint resolved all four jobs in the `master` simulation. A local
locked environment installed and imported the course dependencies and ran
each job with the shared uv command. All three linters reported violations
for a disposable Python fixture, and the lint job exited with status 1.
The four jobs logged to stderr, and the linters discovered source in a
nested directory while skipping the virtual environment.

- [x] Scope workflow rules to Module 3 changes and verify pipeline eligibility for merge requests, existing branch pushes, and new branches.

The local workflow check evaluated 14 cases using the parsed YAML and
representative Git diffs. It covered Module 3 and unrelated changes, new
branches, merge-request deduplication, and sources without a branch push.
The job definitions matched the previous configuration. GitLab CI Lint
requires authenticated project access for server-side validation.

## Current behavior at archive

Project settings, token handoff and S3 variables remain. The taxi import
replaced placeholders with five jobs in one stage. The baseline reflects the
job dependencies and manual deployment.
