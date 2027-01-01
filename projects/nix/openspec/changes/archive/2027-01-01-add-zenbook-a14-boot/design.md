## Context

The NixOS 26.11 release used by the installer provides Linux 7.4 and
the UX3407NA device tree. Some drivers are built into that kernel.

## Decisions

Lock the release by URL and content hash. Use the same ARM64 package
set for the module's kernel and firmware. Specify the kernel series
and board name directly. The flake check uses the locked NixOS modules
and can run without a host channel.

Make early drivers available on demand and let NixOS include dependencies.
Keep bootloader configuration and display workarounds with each image.

## Risks / Trade-offs

Kernel and firmware updates require a deliberate pin change and another
check of the board files. The check cannot verify physical device support.
