## Decisions

Use NixOS systemd-boot support. With a named ARM64 device tree, NixOS
includes it in the boot specification and installs it with the kernel
and initrd. Keep disk layout and EFI variable policy with the consumer.

## Risks

A virtual boot can verify the loader and file layout. Physical hardware
still needs testing.
