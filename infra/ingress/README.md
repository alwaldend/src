---
title: ingress
date: 2026-07-25
description: Public Traefik ingress and WireGuard access to DC1
tags:
  - ingress
  - public
  - traefik
---

## Architecture

This diagram describes the maintained architecture source, not live inventory or service health.
The [Mermaid source](docs/architecture.mmd) is authoritative; Bazel renders its light and dark SVGs.

[![Ingress architecture](docs/assets/architecture.svg)](docs/assets/architecture.svg)

## External Traefik discovery

Ingress owns the discovery chart in `charts/traefik-discovery`.
The [Flux workload root](../flux/tf/README.md) installs it in the Flux cluster.

Bazel packages the [shared Helm helpers](../../projects/helm_charts/README.md)
inside `traefik-discovery.tgz`. The `discovery` release creates the
`discovery-public` ServiceAccount. Override `serviceAccounts` to replace
the suffix list. The chart prefixes each suffix with the release's full name.

The `discovery` Role allows reads and watches of Services, EndpointSlices,
Ingresses and Secrets in `infra-ingress-traefik-discovery`. Keep unrelated
Secrets out of this namespace. The binding grants no access to `flux-system`,
cluster resources or status updates.

The public gateway connects over WireGuard to the MetalLB address of
the Flux cluster's Traefik Service on TCP 443. Ansible reads the address
of `ingress.flux.alwaldend.com` from [Flux DNS](../flux/dns/dnsconfig.json).
The gateway verifies the backend certificate against `operator.flux.alwaldend.com`.
Before switching the route, verify that MetalLB advertises the address and
the gateway can reach it over HTTPS with the Operator TLS name.

Flux setup reads the gateway's WireGuard address from the ingress
inventory for its private API firewall.

No gateway token is issued here. For discovery, use a short-lived token,
restrict the Kubernetes Ingress provider to `infra-ingress-traefik-discovery`, set
`disableClusterScopeResources=true` and leave status publishing off.
Use an ingress class annotation in this mode. Publish routes and reachable
backends in that namespace before switching traffic.

## Split DNS

Both views of `ingress.alwaldend.com` point to the public gateway.
The [Flux Operator](../flux/README.md#operator-network-access) uses this
gateway globally. In DC1 its alias points to `ingress.flux.alwaldend.com`.
Browsers validate the Vault-issued server certificate directly on cluster
Traefik. Only the public gateway requires a client certificate. Both paths
use Vault login.

[Nextcloud](../nas/truenas/README.md#nextcloud-https) uses direct HTTPS
from DC1. Public clients reach the same app through Traefik, which requires
a trusted client certificate and verifies the NAS certificate against
`cloud.alwaldend.com` over WireGuard. Ansible renders the upstream IP from
the NAS backend A record so the proxy cannot reuse a stale DNS answer for
the management UI. Redeploy the route when the app address changes.

## Public ingress probe

On the public gateway, Traefik obtains a Let’s Encrypt certificate for
`ingress.alwaldend.com`. Every HTTPS path on that hostname requires a trusted
client certificate and returns an empty HTTP 418 from `noop@internal` after
authentication. Probe from the global DNS view and expect 418.

## Run ansible

```sh
bazel run //infra/ingress/ansible
```

Services in `traefik_services` must use a backend `target` that resolves from
the ingress hosts without resolving back to ingress. Define a dedicated
site-local address, conventionally prefixed with `dc1.`, in the owning
service's DNS configuration and use that address as the target.

## Provision ingress

The [Terraform setup root](tf_setup/README.md) provisions the public
gateway and WireGuard connection. The playbook targets the `ingress` group.

## SSH diagnostics

Use the ingress AppRole and the same Vault-signed SSH credentials as
Ansible. The target verifies the gateway hostname against the SSH server CA.

```sh
bazel run //infra/ingress:ssh -- ansible@host1.ingress.alwaldend.com 'systemctl is-active traefik'
```

## Update signed image url

- Create a signed url: https://yandex.cloud/ru/docs/storage/operations/objects/link-for-download
- Update the secret: `alwaldend.com/vault1/approles/src_infra_ingress/image`

## Recreate VMs

```sh
bazel run //infra/ingress/tf_setup:tf_setup.plan -- -replace 'module.yc.yandex_compute_disk.vpc["host1"]'
```

## Regenerate wireguard keys

- Regenerate private and public keys:
  ```sh
  wg genkey | tee host1.privatekey.txt | wg pubkey >host1.publickey.txt
  wg genkey | tee host2.privatekey.txt | wg pubkey >host2.publickey.txt
  wg genkey | tee router.privatekey.txt | wg pubkey >router.publickey.txt
  cat - >data.json <<EOF
  {
    "wg_public_keys": {
      "host1": "$(cat host1.publickey.txt)",
      "host2": "$(cat host2.publickey.txt)",
      "router": "$(cat router.publickey.txt)"
    },
    "wg_private_keys": {
      "host1": "$(cat host1.privatekey.txt)",
      "host2": "$(cat host2.privatekey.txt)",
      "router": "$(cat router.privatekey.txt)"
    },
    "wg_preshared_keys": {
      "host1": "$(openssl rand 32 | base64)",
      "host2": "$(openssl rand 32 | base64)"
    }
  }
  EOF
  bazel run infra/ingress:vault.kv_put -- -format json alwaldend.com/vault1/approles/src_infra_ingress/wireguard "@${PWD}/data.json"
  rm data.json *.privatekey.txt *.publickey.txt
  ```
