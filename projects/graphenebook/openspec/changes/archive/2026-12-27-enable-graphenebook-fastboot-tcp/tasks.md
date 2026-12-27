## 1. PC transport

- [x] 1.1 Reproduce the missing transport and test Fastboot selection and forwarding.
- [x] 1.2 Initialize the EFI controller, select Fastboot and relay TCP on loopback.

## 2. Validation

- [x] 2.1 Verify queries with the host client, port lifecycle, disk integrity and default boot.
- [x] 2.2 Document the command, host requirements and limitations.

## Evidence

- QEMU rejected GBL's IPv6 link-local address in its user network forwarding
  rule. GBL started the TCP transport with an EFI boot index on the E1000E
  and a private TAP. The launcher tests cover NIC selection, serial input,
  address restrictions, duplex forwarding and cancellation.
- On KVM the host Fastboot client reported `gbl.15656496`, `is-userspace: no`
  and `partition-size:boot_a: 0x4000000` on separate connections to the
  same VM. Tested the desktop disk as NVMe and read-only USB media.
- A second launcher rejected an occupied port. Ctrl+C, guest reboot and
  `continue` released the listener. Only `continue` resumed the PC boot.
  The original raw disk matched its reference byte for byte and the
  firmware hashes were unchanged. The plain PC still reached the UEFI
  shell and enumerated the NVMe controller.
