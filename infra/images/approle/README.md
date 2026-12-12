---
title: Images Vault AppRole
---

This Terraform root manages the `src_infra_images` AppRole and its
identity. Members of `global_admins` can issue SecretIDs for the role.
The role uses the shared module's standard policies for its own KV
namespace and secrets explicitly shared with it. Its Yandex Cloud policy
allows it to read the credentials for the `src-infra-images` folder.

The [Vault configuration](../../vault/tf/README.md) includes the service
entity in the Forgejo login and package writer groups for OCI publication.
[Forgejo](../../forgejo/tf/README.md) assigns the package writer team.

An operator can review the root with
`bazel run //infra/images/approle:tf.plan` after the shared Vault AppRole
auth mount, `secrets` KV mount, and `global_admins` group are provisioned.
To deploy the reviewed configuration, run
`bazel run //infra/images/approle:tf.apply`.
