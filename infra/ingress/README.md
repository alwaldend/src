---
title: ingress
date: 2026-07-25
description: Traefik ingress and backend routing for public services
tags:
  - ingress
  - public
  - traefik
---

## Architecture

This diagram describes the maintained architecture source, not live inventory or service health.
The [Mermaid source](docs/architecture.mmd) is authoritative; Bazel renders its light and dark SVGs.

[![Ingress architecture](docs/assets/architecture.svg)](docs/assets/architecture.svg)

## Run ansible

```sh
bazel run //infra/ingress/ansible
```

Services in `traefik_services` must use a backend `target` that resolves from
the ingress hosts without resolving back to ingress. Define a dedicated
site-local address, conventionally prefixed with `dc1.`, in the owning
service's DNS configuration and use that address as the target.

## Apply terraform

```sh
bazel run //infra/ingress/tf
```

## Update signed image url

- Create a signed url: https://yandex.cloud/ru/docs/storage/operations/objects/link-for-download
- Update the secret: `alwaldend.com/vault1/approles/src_infra_ingress/image`

## Recreate VMs

```sh
bazel run infra/ingress/tf -- -replace 'yandex_compute_disk.vpc["*"]'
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
