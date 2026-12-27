## Context

The pinned crosvm backend needs two TAP devices. The viewer and the
Android guest need independent addresses. The initial isolated launcher
provided only loopback.

## Goals / Non-Goals

Support outbound IPv4 and DNS while keeping ADB and WebRTC private.
Host services, port forwarding and persistent networking are outside scope.

## Decisions

Create a temporary user and network namespace before Bubblewrap. Connect
two host `pasta` processes with automatic forwarding disabled in both
directions. Configure the viewer interface directly and bridge the guest
uplink to Cuttlefish for DHCP. Enter Bubblewrap as the invoking user for
boot and browsing. Keep the existing loopback path for offline sessions.

## Risks / Trade-offs

Online sessions can reach networks accessible to the host. The setup
depends on Linux TAP support and the pinned desktop's Ethernet layout.
Test app connectivity and clean shutdown with every guest update.
