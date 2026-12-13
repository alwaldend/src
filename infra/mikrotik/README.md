---
title: Mikrotik
date: 2025-08-30
description: DC1 RouterOS configuration, router DNS, and service accounts
languages:
  - rsc
tags:
  - mikrotik
---

The [Vault AppRole project](approle/README.md) manages the identity and
policies used by the MikroTik Terraform roots.

The [Terraform package](dns/README.md) prepares owner-local DNS management.
Router exports remain documentation inputs and are not applied by that package.
The separate [accounts package](accounts/README.md) provisions one login
per direct AppRole member of `src_infra_mikrotik_api_writer`, currently
[printers](../printers/README.md) and [website DNS](../../projects/alwaldend.com/dns/).
Membership grants [router-wide write access](accounts/README.md#permissions).
Printer DNS and its Wi-Fi exception belong to that project. Follow its
[state migration](../printers/docs/state-migration.md) before applying the DNS
root after this move.

The [NTP package](ntp/README.md) manages Router1's upstream time sources and
its NTP server for the wired LAN.

## DC1 architecture

This diagram describes the maintained architecture source, not live inventory or service health.
The [Mermaid source](docs/dc1.mmd) is authoritative; Bazel renders its light and dark SVGs.

[![DC1 architecture](docs/assets/dc1.svg)](docs/assets/dc1.svg)

## Deployment

- Open [Winbox](https://help.mikrotik.com/docs/spaces/ROS/pages/328129/WinBox)
- Open new terminal
- Run `/export`
- Copy output

## Links

- Website: https://mikrotik.com
- Docs: https://help.mikrotik.com/docs/spaces/ROS/pages/328155/Configuration+Management

## Exports

### Router1

{{< readfile file="router1.rsc" code="true" lang="rsc" >}}

### Router2

{{< readfile file="router2.rsc" code="true" lang="rsc" >}}
