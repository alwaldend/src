---
title: Native push mirrors
description: Forgejo native HTTPS push mirror configuration
---

Terraform manages native Forgejo HTTPS push mirrors declared in the catalog.
The packaged `push_mirror` command creates and removes the matching mirrors.
Vault supplies
the separate GitHub and GitLab destination credentials under the Forgejo
AppRole's `push_mirrors/<destination>` paths. Tokens stay out of this Forgejo
Terraform root's state.

The branch filter combines the catalog's default branch with `releases/*`.
Forgejo also sends all tags and uses its native HTTPS LFS transfer. The
mirrors synchronize on commits and every eight hours.

The command adopts a matching HTTPS mirror without writing to Forgejo.
Forgejo's API requires deleting and recreating a mirror to change its filter.
Before creating a mirror, the command checks that the source advertises
trunk and verifies the destination refs. A failed creation can be retried
through Terraform.

The first filtered sync prunes previously mirrored development branches from
the destination. Confirm that pruning is intended before applying the plan.
The preflight requires their tips to be recoverable from the source. The
command requires Git on the controller. Refresh cannot detect remote drift.

Before removing or replacing a mirror already managed before the destroy hook
was added, apply the normal plan once to record its source and destination
selectors in Terraform state. To delete a mirror, remove its catalog entry
and apply. For Vault-backed clone URLs, keep that Vault record available
until the removal finishes.

Add a `github` or `gitlab` entry under `forgejo.push_mirrors` in the
repository's catalog file. See [`src.json`](../../repos/orgs/alwaldend/repos/src.json)
for an example. Set `username` and `vault_key` for each destination and
include the corresponding destination forge in the same repository file.
Use `oauth2` for GitLab or the PAT owner's GitHub login.
Store the `token` field in the Forgejo AppRole's `push_mirrors/<vault_key>`
record.

For a destination managed outside the catalog, set `url_from_vault` and
store its HTTPS clone URL as `remote_url` beside `token`. Apply the
[Module 3 GitLab root](../../../projects/mlops_2026/gitlab/README.md)
first to populate that record for the course mirror. The preflight
authenticates to the destination and allows a fast-forward of its default
branch after Forgejo verifies the ancestry. Each other destination ref
must match its counterpart at the source.

```sh
bazel run //infra/forgejo/tf_mirrors:tf.plan
bazel run //infra/forgejo/tf_mirrors:tf.apply
```

## Replace a mirror credential

After writing the new token to its Vault record, replace the selected
catalog instance. Terraform removes the mirror, then recreates it with
its configured filter and schedule.

```sh
bazel run //infra/forgejo/tf_mirrors:tf.apply -- \
  '-replace=module.push_mirrors.terraform_data.push_mirror["alwaldend/src:gitlab_mlops_module_3"]'
```
