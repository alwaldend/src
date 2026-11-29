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
