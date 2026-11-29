---
title: MLOps GitLab Vault AppRole
---

This Terraform root owns the Vault identity for the
[MLOps GitLab Terraform project](../tf/gitlab/README.md).
It uses the shared Vault admin configuration in `//infra/vault:al`.
It requires the shared `secrets` mount, AppRole auth backend, and
`global_admins` group. A Vault administrator can review it with:

```sh
bazel run //projects/mlops_2026/approle:tf.plan
```

Apply the reviewed AppRole configuration before storing the GitLab credential.
Forgejo setup must publish the sibling `commit_signing_public` record before
applying this root's read grant. The course AppRole can read that exact
public-only entry. During cutover, the plan also proposes removing the
superseded MLOps-owned public entry. Review and authorize that removal as part
of the cutover after Forgejo's public record is available.
