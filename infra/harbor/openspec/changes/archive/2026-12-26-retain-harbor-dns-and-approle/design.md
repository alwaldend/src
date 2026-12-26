## Ownership

Use a separate Harbor AppRole backend and keep the existing DNS backend.
Preserve Vault object names, Terraform addresses where possible, and identity
memberships. Use shared Vault lookups for the identities and groups that cross
root boundaries.

## State transfer

On 2026-11-30, Terraform moved 40 bindings from shared Vault into the Harbor
AppRole backend. Native state moves preserved resource attributes and
provider-private data, including the existing OIDC credentials. The DNS
access policy moved from its indexed shared address to the Harbor root.

The Harbor plan reported no changes. Shared Vault released the 40 original
bindings under its state lock. The final address checks confirmed exclusive
Harbor ownership and preserved every other shared Vault binding. The
temporary Terraform transfer declarations were removed after verification.

After cleanup, the Harbor plan and the shared Vault plan scoped to the
AppRole and Ansible membership groups both reported no changes.
