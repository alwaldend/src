## Context

Forgejo owns ongoing native push synchronization for `alwaldend/src`.
HTTPS transfers Git LFS objects. The pinned Forgejo Terraform provider
supports pull mirroring, and Forgejo's API supports push-mirror discovery
and creation.

## Design

Use the existing Terraform bootstrap pattern with a packaged Go command.
The catalog supplies the source repository and destinations. The command
uses the existing Forgejo controller credential and reads destination
credentials from Vault only when it needs to create a mirror. Terraform
state carries no secret inputs.

Set the native branch filter from the catalog's default branch and the
`releases/*` namespace. Forgejo adds its tag refspec to the filtered mirror.
An exact match is adopted without an API write. Fail closed on conflicting
mirrors or incomplete discovery.

Proceed with native filter reconciliation. Forgejo 17.0.1 exposes only
create and delete operations for push mirrors through its API. Replacing the
entry keeps native scheduling and LFS transfer. A separate synchronization
job would also need to own those functions. An unfiltered mirror continues
publishing development refs.

Before creating or replacing a mirror, require the source trunk and verify
that each destination branch and tag has the same object ID in Forgejo.
Forgejo's filtered mirror push prunes excluded destination branches, so
this check requires their tips to remain recoverable from their source refs.
Read the destination credential before removing the old mirror. A retry can
create a missing mirror or adopt a completed replacement. The Terraform
backend lock serializes reconciliation.

Terraform runs the creation and removal commands at the corresponding points
in the resource lifecycle. State retains the repository and destination
selectors so the removal still identifies its mirror after the catalog
entry is gone. The desired filter triggers replacement. Refresh does not
detect live drift.

For the course destination, the catalog names a Vault record that carries
the clone URL and project token. Use authenticated ref discovery without
storing an HTTP credential in Git configuration. Accept a differing
destination trunk only when Forgejo confirms that it is an ancestor of the
source trunk. Keep the original checks for all other refs.

Replace the selected Terraform instance after a credential change. The
creation command reads the new Vault value and checks refs before activating
the mirror.
