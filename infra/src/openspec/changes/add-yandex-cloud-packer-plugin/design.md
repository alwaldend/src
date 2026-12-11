## Context

The XenServer plugin provides the existing Bazel packaging pattern. Packer
expects locally installed plugin executables to be registered under their
source address.

## Decisions

- Use `rules_binary_toolchain` with separate Linux x86-64 and ARM64 archives.
  The checked-in SHA-256 pins make builds reproducible and constrain downloads
  to the publisher's verified release artifacts.
- Document `packer plugins install --path` with `PACKER_PLUGIN_PATH` so each
  consumer can install the resolved executable into its own plugin directory.
- Run `describe` on the Bazel output, install it with Packer, and verify
  discovery using `packer plugins required` against a minimal template. These
  checks run without connecting to a cloud account.

## Risks / Trade-offs

Future upgrades require verifying new upstream archives and checking plugin
discovery with the repository's pinned Packer release.
