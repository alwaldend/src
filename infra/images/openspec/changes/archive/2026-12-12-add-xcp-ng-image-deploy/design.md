## Decisions

- Use `xenserver-iso` from the pinned Vates plugin. Each image has its own
  configuration and takes checksummed installer media. The pinned prepared
  disks are still available to the existing import commands.
- Fedora boots a Kickstart installer and checks the installed guest through
  SSH before cleaning the build identity. Talos uses the Image Factory
  NoCloud ISO and an unattended-install seed with no machine identity.
  A local Talos API check gates template creation on completed installation.
- Keep successful templates in the pool and skip export. Operators choose
  unique template names and supply the build network and storage repositories.
- Reuse the XCP-ng Vault-backed host login. Verify both Packer configurations
  and Bazel launchers offline.
