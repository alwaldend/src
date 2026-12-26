## Context

The original site name had NS records. A CNAME cannot coexist with
them. The instance group has zero members.

## Goals / Non-Goals

Provide a DNS alias without managing compute, addresses or traffic
distribution in the DNS roots.

## Decisions

Use the global DNS module for the CNAME and two NS records. A dedicated
public Yandex zone named `static-site-origin` serves the CNAME target.
Hosting publishes its reserved IPv4 address at the apex. The DNS roots
require neither a running VM nor access to hosting state.

## Risks / Trade-offs

The origin needs to exist before delegation. The cutover moved the
parent NS records before publishing the alias. The old zone contained
only NS and SOA records when it was removed. A public address resolves
even while the group is empty.
