## Context

See `proposal.md`. Minisign 2.0.0 adds post-quantum SLH-DSA signatures and
signs release assets with both Ed25519 (`.minisig`) and SLH-DSA (`.minisig2`)
keys. Minisign 0.12 and earlier verify only the Ed25519 signature.

## Decisions

- Select stable 2.0.0, published 2026-12-05. Pin the single Linux release
  archive for both platform archives; it carries
  `minisign-linux/x86_64/minisign` and `minisign-linux/aarch64/minisign` at
  the same extracted paths as 0.12, so the lock keeps its existing shape.
- Record the archive SHA-256 in SRI form in the package lock. Verify the
  archive against the publisher's official-release Ed25519 key from the
  upstream README, using the pinned 0.12 binary, before trusting the digest.
- Keep the alias, platform constraints, and module registration unchanged.
  Regenerate generated module data through the owning workflow and confirm the
  module lock is unaffected.
