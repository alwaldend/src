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

## Website ownership

The [website DNS root](../../../projects/alwaldend.com/dns/) routes the
public apex and `www` to the production Nanos guest. Download retains the
fallback site from the [earlier cutover](../../dns/openspec/changes/archive/2026-12-26-activate-public-download-site/evidence.md).
