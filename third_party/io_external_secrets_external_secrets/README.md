---
title: External Secrets Operator
description: Pinned External Secrets release manifest and license
---

The [upstream release](https://github.com/external-secrets/external-secrets/releases)
includes the CRDs, controller, webhook and certificate controller in one
manifest. Preserve the upstream bytes and Apache 2.0 [license](LICENSE).
The [reusable base](../../projects/kustomization/external-secrets/kustomization.yaml)
sets the namespace and pins all three workloads to the same Forgejo index.

When updating [the pins](include.MODULE.bazel), compare the manifest with
the release asset digest and the license with the tagged source. Update the
[image inventory](../../infra/images/defs/external_secrets/images.json) and
review the rendered webhook references, permissions and command arguments.

```sh
bazel run //third_party/io_external_secrets_external_secrets:update
bazel test //third_party/io_external_secrets_external_secrets:update_tests //infra/flux/sync:external_secrets_test
```
