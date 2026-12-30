---
title: Terraform dependencies
description: Shared provider archive declarations for repository Terraform targets
---

`include.MODULE.bazel` owns the repository's Terraform provider versions,
immutable release URLs, and SHA256 integrity. Consumers select the generated
provider labels through the public
[rules_terraform](../../tools/rules_terraform/README.md) rules. One version is
selected per provider source; the rule module's resolution boundary can support
an explicit override policy later.

The [3x-ui provider](../com_github_batonogov_terraform_provider_threexui/README.md)
supplies its mirror ZIP from a patched source build.

The pins were verified against the publishers' release checksums listed by the
[Terraform registry protocol](https://developer.hashicorp.com/terraform/internals/provider-registry-protocol).
Provider downloads use Bazel's verified downloader. Terraform installs only
from the selected runfiles mirror and writes provider locks in runtime workspaces.

For [Kustomize](https://github.com/kbst/terraform-provider-kustomization),
declare `kbst/kustomization` in Terraform and select
`@terraform_provider_kbst_kustomization//:provider` in the Bazel target's
`providers`. The [offline test](test/kustomization.tftest.hcl) renders a
local ConfigMap with `kustomization_build` without a cluster connection.
Kustomize rejects runfile symlinks that resolve outside the resource root.
Stage the overlay and its bases as regular files with their relative paths
intact, as in the [test launcher](test/kustomization_test.sh).

The [Local provider test](test/provider_installation_test.go) checks installation
with the declared provider, failure without it, and isolation from inherited
registry and cache settings. When updating a pin, check consuming Terraform
constraints and run `bazel test //third_party/terraform/test:all`.
