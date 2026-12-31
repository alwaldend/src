## Context

The existing dev VM root owns the Xen Orchestra runner. A missing opt-in on
that root could otherwise destroy a rented VM during unrelated maintenance.

## Goals / Non-Goals

Isolate the rental lifecycle. Leave toolchain setup to the developer and keep
CI, DNS and automatic cleanup outside this change.

## Decisions

Use a separate Vault backend, a single enable switch and an inline boot disk.
A dynamic address and a dedicated security group with one SSH source avoid
a reserved IP and public services. Reuse the repository Fedora image and cloud-init.

## Risks / Trade-offs

Capacity or quota can prevent launch. Preemption retains the disk and interrupts
builds. Export work before teardown and check for residual resources after failures.
