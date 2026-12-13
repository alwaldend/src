## Why

The website needs independent credential rotation for DC1 DNS.

## What Changes

Move the provisioning AppRole and its policies to an independent MikroTik Terraform root.

Provision a RouterOS login per direct Vault writer group member. Publish each login under its AppRole sharing path. Preserve the existing printers and website logins and passwords.

## Capabilities

### New Capabilities

- `website-dns-account` defines website dns account.

## Impact

Printer firewall, printer DNS and website DNS authentication on router1.
