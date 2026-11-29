## Context

The repository already pins the GitLab provider and packages Terraform through AL.

## Decisions

Place the root at `tf/gitlab`. Set the API endpoint explicitly in the provider
configuration so an inherited environment cannot redirect the token. Inject
the token and HTTP state backend through AL using the Vault-managed course identity.

Keep the AppRole root in `approle` alongside the GitLab Terraform root.
Use `//infra/vault:al` and the Vault admin state backend, following
`infra/grafana/approle`. Register only the AppRole package for Vault admin
configuration and allow both operator packages to consume shared tooling.
Preserve the AppRole name, secret paths, and state backend path.

Forgejo setup publishes the public key beside its cached private pair.
The MLOps AppRole root grants exact-path read access to Forgejo's public
record, which AL injects into the GitLab Terraform root.

Read `metadata.sshpubkey` directly from the Vault `simeonwarrenbot` entity
using the project AppRole's exact-path read grant. Use the provider's
current-user SSH key resource for this key. Run the shared GitLab signing-key command
from a Terraform provisioner to enroll the Forgejo instance key. The command
checks for a matching key and scope on retry.
