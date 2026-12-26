## Offline import check

Build `//infra/xcp_ng:xo_import_talos_template` and inspect its runfiles
manifest. The compressed input resolved to the output of
`//infra/images/defs/talos_nocloud:local`. Before the change the import
target had no dependency path to that rule.

After decompression, `sfdisk --verify` passed. The EFI partition contained
`Talos-v1.14.8.efi` with `talos.platform=nocloud` in its command line and
`xen-guest-agent` version `0.4.0-g5c274e6` in its initrd extension manifest.
Converting the raw disk with the importer's dynamic VHD options and running
`qemu-img compare` confirmed identical guest-visible contents.

No template was uploaded and no VM was booted.

## Local installer

Two Linux builds produced the pinned installer digest in `images.json`.
The amd64 installer contained the NoCloud kernel command line and Xen
guest agent 0.4.0-g5c274e6 in the initrd. The existing compressed boot
disk retained its SHA-256. The publication command copied the local
layout and verified the Forgejo tag. An independent registry read
returned the same manifest digest on 2026-12-17.
