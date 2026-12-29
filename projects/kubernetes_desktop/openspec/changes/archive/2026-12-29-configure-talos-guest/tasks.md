## 1. Configure the guest

- [x] 1.1 Test configured boot and cleanup on generation failure.
- [x] 1.2 Supply single-node and desktop patches through a private NoCloud seed.

## 2. Verify and document

- [x] 2.1 Verify the settings and boot the project disk in QEMU.
- [x] 2.2 Document customization, secret lifetime and the bootstrap boundary.
- [x] 2.3 Verify that interrupting the launcher restores the terminal and removes the guest.

## Verification

The previous image entered maintenance mode and failed the new boot
check. The NoCloud guest read the seed and applied the project hostname.
Declaring both VirtIO devices explicitly kept the system disk on
`/dev/vda` and the read-only seed on `/dev/vdb`. The serial log showed
VirtIO graphics and a successful API health check.

The generated control plane had no scheduling taint and included both
desktop rules. The seed used a private directory and owner-only files.
The boot and invalid patch tests verified cleanup. Cluster bootstrap and
a GNOME session remain outside this check.

Sending SIGTERM to the launcher left the terminal in raw mode when
QEMU was killed immediately. Allowing QEMU to exit gracefully restored
the original terminal settings and removed the guest on both SIGTERM
and SIGHUP.
