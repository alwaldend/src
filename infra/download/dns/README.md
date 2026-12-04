---
title: Download DNS
description: Cloudflare and RouterOS aliases for static hosting
---

Owns the component's `dnsconfig.json` through the shared DNS module. Public
download requests follow the delegated Yandex host. Local download requests
follow the DC1 inventory hostname. The apex and `www` keep their existing
owner.

This root selects only DNS credential injection and its own state backend.
It does not authenticate with either VM provider or require either VM's state.

## Local DNS preparation

Apply this component's DNS before configuring the local host. Confirm that
`host1.dc1.download.alwaldend.com`, `download.alwaldend.com`, and
`fdroid.alwaldend.com` resolve to the Download VM in DC1. The inventory A
record is the source for the VM address in Terraform and the hostname Ansible
uses. Its `::ffff` AAAA record follows the existing RouterOS local IPv4 override.
The public apex follows `download.alwaldend.com` through its configured CNAME,
which follows the component-owned Yandex host. The former GitHub Pages A/AAAA
records were removed during the authorized cutover. Renaming the Yandex host
requires no copied endpoint edit in the apex owner. The staged procedure below
records that cutover sequence.

## Staged public apex cutover

The public apex follows the Yandex Download host through `download.alwaldend.com`.
The [public DNS cutover evidence](../../dns/openspec/changes/activate-public-download-site/evidence.md)
records the earlier transition from GitHub Pages. Review public apex changes
in the shared DNS Terraform root.
