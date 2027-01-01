## Decisions

Expose the BIOS and Linux firmware as independent derivations from
`bsp.nix`. Both use the same pinned ASUS download.
Pin the BIOS capsule's digest and keep the capsule outside the Linux
firmware tree and initrd.

## Risks

A BIOS update changes persistent hardware state. Keep installation manual
and document the model check, power requirements and recovery precautions.
