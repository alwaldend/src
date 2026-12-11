## Goals

Run Packer commands against declared inputs and make selected plugins available
without a registry lookup. Provide formats and validation checks for Bazel test
workflows.

## Decisions

- Use caller-selected CLI and plugin targets so existing dependency packages
  retain their version pins. Plugin repositories export the binary and Packer
  source address together.
- Download checksum-pinned archives with the Packer extension. A Bazel alias in
  each dependency package selects its platform archive and preserves `:plugin`.
  The Packer CLI continues to use its existing toolchain.
- Stage template copies and links to supporting data in an invocation directory.
  Packer installs declared binaries with its local installer into an isolated
  plugin directory, including the checksum files it requires.
- Retain the staging directory for explicit builds outside Bazel tests so
  callers can recover relative image outputs. Clean up other invocations.
- Use the existing first-party archive workflow for the ruleset. The consuming
  Bazel module owns the choice and registration of any external toolchains.
  Rules and launcher use a package group owned by the module so the archive
  can be evaluated without monorepo visibility configuration.

## Verification

Run a formatting check, validate a template that requires the pinned XenServer
and Yandex Cloud plugins, and build a local fixture with a manifest
post-processor. These cases expose missing runtime files, plugin lookup
failures, incorrect argument order, and lost relative build outputs without
using live infrastructure.
