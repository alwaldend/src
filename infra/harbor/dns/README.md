---
title: Harbor DNS
description: DC1 records for the registry and Kubernetes API
---

The [DNS inventory](dnsconfig.json) is private to DC1. The existing
`//infra/harbor/dns:tf.<operation>` root manages it independently of
cluster provisioning.

| Hostname                             | Purpose                                          |
| ------------------------------------ | ------------------------------------------------ |
| `harbor.alwaldend.com`               | Registry HTTPS endpoint and Vault login callback |
| `host1.harbor.alwaldend.com`         | Legacy host record                               |
| `controlplane1.harbor.alwaldend.com` | Talos control plane                              |
| `api.harbor.alwaldend.com`           | Stable Kubernetes API alias for the node         |

Before [provisioning](../tf_setup/README.md), verify that the node address is free on
the LAN and that the API alias resolves to it. Check the registry address
separately before assigning it to the service.

Run `bazel test //infra/harbor/dns:cluster.dns_test` to check the normalized
records offline.
