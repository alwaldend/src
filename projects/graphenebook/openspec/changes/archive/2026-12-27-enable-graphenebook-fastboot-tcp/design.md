## Context

The pinned GBL listens on TCP 5554 at an IPv6 link-local address derived
from the Ethernet MAC. QEMU user networking rejects that destination in a
host forwarding rule. OVMF connects the E1000E when the controller has a
boot index after the disks.

## Goals / Non-Goals

Support the standard host Fastboot client on the Q35 profile. Keep the
ordinary UEFI shell, USB priority and two-disk launcher unchanged. Firmware
trust, guest mount configuration and durable flashing are separate work.

## Decisions

Bind an IPv4 loopback listener in the parent and pass its descriptor into
a private user and network namespace. Use a single TAP for QEMU and relay
the Fastboot byte stream to the guest inside the namespace. There is no
external route. Respond to GBL's serial prompt and wait until it announces
TCP before serving clients. Keep the NVMe write overlay and read-only USB.

## Risks / Trade-offs

Other users on the same host can reach the loopback port. Require explicit
opt-in and close the endpoint with the session. Bound startup and surface
missing firmware support or port conflicts. Exercise the pinned GBL prompts
and a real host client on release changes.
