## Context

The pinned provider accepts byte counts and sets both the static and dynamic
maximum from memory_max. Equal dynamic bounds disable ballooning.

## Goals / Non-Goals

Centralize template VM defaults. Keep inventory, guest configuration, credentials
and workload sizing decisions in callers. Migrate callers separately.

## Decisions

Accept whole MiB for RAM and GiB for disks. Derive a half-size minimum rounded
up to a whole MiB unless the caller specifies a floor. Allow equal bounds for
fixed RAM. Preserve disk order and allow a separate repository per data disk.

## Risks / Trade-offs

A guest may run at its minimum during migration. Check guest support and peak
demand before using the default. Changing the maximum can stop a VM.
