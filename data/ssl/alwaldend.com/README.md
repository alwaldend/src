---
title: Alwaldend.com
description: Alwaldend.com certificates
tags:
  - pki
---

## Links

- Generation: https://arminreiter.com/2022/01/create-your-own-certificate-authority-ca-using-openssl/
- Vault: https://developer.hashicorp.com/vault/tutorials/pki/pki-engine-external-ca

## Install on Ubuntu or Fedora

Run this from the repository root on the host where you want to enable trust.
The host needs the distribution's `ca-certificates` package and sudo access.

```sh
bazel run //data/ssl/alwaldend.com:install_ca
```

The installer invokes `sudo` when needed, installs the root and server
intermediate CA certificates into the local system trust store, and refreshes
it using the distribution's native command. Rerunning the target refreshes the
store again.

## Root CA

Source: [./root_ca.crt](./root_ca.crt)

Update: manually

## Intermediate CA1

Source: [./ica1.crt](./ica1.crt)

Update: manually

## Client certificate CA

Source: [pki_ca_clients.crt](pki_ca_clients.crt), a checked-in public certificate.

Refresh: the independent Terraform root in [tf/](tf/README.md) reads Vault's
`pki/ica_clients/cert/ca` endpoint using the existing Vault provider.

## Server certificate CA

Source: [pki_ca_servers.crt](pki_ca_servers.crt), a checked-in public certificate.

Refresh: [tf/](tf/README.md) reads Vault's public `pki/ica_servers/cert/ca`
endpoint. Project builds use these local files without contacting Vault or
depending on infrastructure targets. Infrastructure Terraform manages the
issuers but does not update these snapshots.
