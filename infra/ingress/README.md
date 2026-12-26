---
title: ingress
date: 2026-07-25
description: Traefik ingress for public services and the DC1 LAN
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
`discovery-public` and `discovery-dc1` ServiceAccounts. Override
`serviceAccounts` to replace the list of suffixes. The chart prefixes each
suffix with the release's full name and binds both accounts to the
`discovery` Role. Each account can
get, list and watch Services, EndpointSlices, Ingresses and Secrets in the
`infra-ingress-traefik-discovery` namespace.
Keep unrelated Secrets out of this namespace. Neither account gets access
to `flux-system`, cluster resources or status updates.

These permissions prepare the gateways for Kubernetes discovery. The
existing Operator route still uses the worker NodePort. No gateway token
is issued here. When connecting the gateways, use separate short-lived
tokens, restrict the Kubernetes Ingress provider to `infra-ingress-traefik-discovery`,
set `disableClusterScopeResources=true` and leave status publishing off.
Use an ingress class annotation instead of `spec.ingressClassName` in this
mode. Routes and reachable service backends must be published in that
namespace before switching traffic.

## Split DNS

Both `operator.flux.alwaldend.com` and `cloud.alwaldend.com` alias
`ingress.alwaldend.com`. DC1 DNS points that name at the LAN guest and
global DNS returns the public gateway address. Services with direct DC1
records continue to bypass the LAN proxy. Apply the ingress DNS root first.
Before switching either application alias, wait for the previous public
A record to expire in DC1 caches (300 seconds). Check the gateway name
from DC1 and from a public resolver.

```sh
dig @192.168.10.1 ingress.alwaldend.com A +short
dig @1.1.1.1 ingress.alwaldend.com A +short
```

Continue only when DC1 returns `192.168.10.67` and public DNS returns
`81.26.185.118`. Before changing the NAS alias, check the LAN health URL
and `https://cloud.alwaldend.com/status.php` without a client certificate.
Repeat the Nextcloud check after the cutover. A cached public address
would send LAN clients to the gateway requiring mutual TLS.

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

The [Terraform setup root](tf_setup/README.md) provisions public and LAN
ingress. The Ansible deployment uses one inventory with the `ingress` and
`dc1_ingress` groups.

## SSH diagnostics

Use the ingress AppRole and the same Vault-signed SSH credentials as
Ansible. The target verifies the gateway hostname against the SSH server CA.

```sh
bazel run //infra/ingress:ssh -- ansible@host1.dc1.ingress.alwaldend.com 'systemctl show traefik -p ActiveState -p Result -p NRestarts'
bazel run //infra/ingress:ssh -- ansible@host1.ingress.alwaldend.com 'systemctl is-active traefik'
```

## DC1 LAN ingress

The LAN instance is a Fedora guest on XCP-ng with its own Traefik configuration.
Terraform sets a dynamic memory range of 1–2 GiB for this guest.
DC1 DNS publishes `host1.dc1.ingress.alwaldend.com` at `192.168.10.67`. The guest
allows SSH, HTTP and HTTPS from `192.168.1.0/24` and `192.168.10.0/24`. Its
health endpoint is `https://host1.dc1.ingress.alwaldend.com/ping`. The systemd
watchdog allows 30 seconds between heartbeats and uses a separate HTTP ping listener on loopback because Traefik
checks the entry point without the LAN hostname or TLS. Clients use
the Vault server CA to verify TLS. The site-local Nextcloud route at
`cloud.alwaldend.com` accepts clients without a TLS client certificate. The
NAS DNS root publishes the application aliases.

Both gateways terminate TLS for the [Flux Operator](../flux/tf/README.md#operator-ingress)
and verify the worker certificate against the Operator hostname. They use
the worker address directly to avoid routing back to ingress. The public
gateway also requires a trusted client certificate and reaches the worker
over WireGuard. Both paths use Vault login.

1. Confirm the guest address is available. Review the
   [Ingress AppRole root](approle/README.md) for the existing
   `src_infra_ingress` identity and the DC1 hostname's ACME role.
2. Ensure the ingress AppRole is synchronized in Xen Orchestra and reconcile
   its [resource set](../xcp_ng/tf/README.md) with the DC1 Fedora template,
   network and storage.
3. Use `//infra/ingress/tf_setup:tf_setup.plan` and `tf_setup.apply` to provision
   the guest. Check the boot disk size after cloning, and complete any resize
   before starting Ansible because resizing can restart the guest. Publish the
   private record with the [DNS root](dns/README.md).
4. Verify the guest's SSH host key out of band after cloud-init and deploy with
   `bazel run //infra/ingress/ansible -- --limit dc1_ingress`.
   Without a limit, the playbook runs the LAN group first and the public
   `ingress` group second. Use `--limit ingress` for the public group alone.
5. From DC1, verify the HTTP redirect and check that HTTPS `/ping` returns
   `200 OK` with certificate verification enabled. Vault must resolve the
   hostname through DC1 DNS and reach TCP 80 for ACME renewal.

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
