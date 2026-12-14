---
title: Vast.ai Vault AppRole
description: Project-owned credentials and exact permissions for team key delivery
---

This administrative root manages `src_infra_vastai` using the Vault backend
`tf_backend/approles/src_infra_vastai`. The existing operator can bootstrap
the role. The role reads the configured SSH identity metadata, the
[consumer group](group_vastai_rentals.tf) and the identities
of its direct members. Each consumer gets a separate policy on the issuer
for its exact `vastai` entry. The group itself grants no Vault policies.

## Membership changes

Create the consumer AppRoles first. This root resolves their existing Vault
entities by name and manages the group without reading it during bootstrap.

For additions, add the AppRole name to `rental_members` in
[group_vastai_rentals.tf](group_vastai_rentals.tf). Reconcile this root,
then the team root. Review the plan for unexpected key replacements.

For removals, move the name from `rental_members` to `retiring_members`
and reconcile this root. This preserves the exact delivery permissions
while excluding the consumer from the group. Reconcile the team root to
revoke its key and delete its entry. Then remove the retiring name and
reconcile this root to drop the remaining permissions.
