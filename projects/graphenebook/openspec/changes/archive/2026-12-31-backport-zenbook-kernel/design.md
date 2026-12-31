## Context

The locked kernel already contains several Glymur platform drivers.
The x86 desktop and generic ARM64 target have different hardware requirements.

## Goals / Non-Goals

Produce a testable Image and DTB from the existing checkout. A working
desktop, verified hardware support and installation media are out of scope.

## Decisions

Pin selected upstream Linux files with checksums, preserve their licensing
and apply compatibility changes to the kernel sources before Kbuild.
Use Linux 7.4 for the Zenbook device tree and missing clock and PHY
support. Use 7.2 for three power management drivers because it supports
the board's PMICs without requiring newer RPMh and allocation interfaces.
Layer the board configuration on top of the existing ARM64 profile.
Check the compiled device tree and embedded configuration.

## Risks / Trade-offs

A newer device tree can reference interfaces absent from the older kernel.
Verify the minimum boot and storage dependencies. Only hardware tests can
confirm that firmware handoff and device enumeration work.
