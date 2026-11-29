---
title: Pve
date: 2026-05-11
description: Proxmox cluster configuration, resource pools, and VM bootstrap
tags:
  - ansible
  - pve
---

## Archive/Proxmox

This archived diagram preserves the historical source topology.
The [Mermaid source](docs/archive-proxmox.mmd) is authoritative; Bazel renders its light and dark SVGs.

[![Archive/Proxmox architecture](docs/assets/archive-proxmox.svg)](docs/assets/archive-proxmox.svg)

## Links

- Docs: https://www.proxmox.com/en/products/proxmox-virtual-environment/overview

## Deployment

```sh
bazel run //infra/pve/ansible # host setup
bazel run //infra/pve/tf/tf.apply # tf setup
```

## Recreate the test VM

```sh
bazel run //infra/pve/tf:tf.apply -- --replace module.vm_cloudinit_test.proxmox_vm_qemu.vm
```

## Cloud-init snippet update

```sh
bazel run //infra/pve/ansible -- --tags pve_snippets
```

## Update ACME account

- Create an EAB:
  ```sh
  bazel run //infra/dc1/vault -- write -f pki/ica_servers/roles/src_infra_dc1_pve1_pki_server/acme/new-eab
  ```
- Login as `root@pam`
- Go to Datacenter -> ACME
- Create a new account with the EAB and a directory:
  ```
  https://vault.dc1.alwaldend.com:8200/v1/pki/ica_servers/roles/src_infra_dc1_pve1_pki_server/acme/directory
  ```

## Pve token

- Create a token with Privilege Separation
- Grant it required roles
- Create json:
  ```json
  {
    "token_id": "",
    "token_secret": ""
  }
  ```
- Write the data:
  ```sh
  bazel run //infra/pve:vault.kv_put alwaldend.com/vault1/approles/src_infra_dc1_pve1/pve_token @"${PWD}/data.json"
  ```
