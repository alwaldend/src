---
title: Images Vault AppRole
---

This Terraform root manages the `src_infra_images` AppRole and its
identity. Members of `global_admins` can issue SecretIDs for the role.
The role uses the shared module's standard policies for its own KV
namespace and secrets explicitly shared with it.

An operator can review the root with
`bazel run //infra/images/approle:tf.plan` after the shared Vault AppRole
auth mount, `secrets` KV mount, and `global_admins` group are provisioned.
To deploy the reviewed configuration, run
`bazel run //infra/images/approle:tf.apply`.
