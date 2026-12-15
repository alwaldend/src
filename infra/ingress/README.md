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

## Public ingress probe

After deployment, Traefik obtains a Let’s Encrypt certificate for
`ingress.alwaldend.com`. Every HTTPS path on that hostname requires a trusted
client certificate and returns an empty HTTP 418 from `noop@internal` after
authentication. Configure monitors to expect 418. This checks only the gateway.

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

## DC1 LAN ingress

The LAN instance is a Fedora guest on XCP-ng with its own Traefik configuration.
DC1 DNS publishes `host1.dc1.ingress.alwaldend.com` at `192.168.10.67`. The guest
allows SSH, HTTP and HTTPS from `192.168.1.0/24` and `192.168.10.0/24`. Its
health endpoint is `https://host1.dc1.ingress.alwaldend.com/ping`. Clients use
the Vault server CA to verify TLS. The site-local Nextcloud route at
`cloud.alwaldend.com` accepts clients without a TLS client certificate. The
NAS DNS root publishes the split DNS alias.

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
