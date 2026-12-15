## Context

The public site name currently has NS records. A CNAME cannot coexist
with them. The instance group has zero members.

## Goals / Non-Goals

Provide a DNS alias without managing compute, addresses or traffic
distribution in the DNS roots.

## Decisions

Use the global DNS module for the CNAME and two NS records. A dedicated
public Yandex zone named `static-site-origin` serves the CNAME target.
The instance group registers VM addresses at its apex. The DNS roots
require neither a running VM nor access to hosting state.

## Risks / Trade-offs

The existing zone has no site address or serving VMs. Create the origin
before moving the parent NS records and publishing the alias. Remove the
empty site zone once the parent no longer delegates to it. Cached referrals
may briefly fail, but there is no running site to interrupt.
