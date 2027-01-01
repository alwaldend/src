## Context

The kernel's device tree expects DSP files specific to the UX3407NA.
The generic Linux firmware package also carries files for this laptop.

## Decisions

Use the caller's Nixpkgs to extract the checksum-pinned ASUS package
without running the Windows installer. Prefer the board files over
generic files at the same paths. Request the early firmware by name
and let NixOS resolve compression. Keep kernel choice and boot policy
with the consumer.

## Risks / Trade-offs

Verify the installed paths and the initrd separately. File checks
cannot establish that a device works on the physical laptop.
