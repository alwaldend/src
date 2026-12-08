## Why

The repository pins Minisign 0.12 in the shared binary toolchain lock at
`third_party/com_github_jedisct1_minisign`. The user requested an update, and
the publisher's latest stable release observed on 2026-12-08 is 2.0.0.

## What Changes

- Update the existing Linux release lock to 2.0.0 with the publisher's
  release signature and the matching archive digest in SRI form.
- Preserve the binary alias, both platform archives, and the toolchain
  registration.
- Verify the new binary through the toolchain alias and its consumer.

## Capabilities

No new capability contract: maintenance of an existing dependency.

## Impact

`tools/bzlenv` receives the new binary through the shared alias on its next
build. Minisign 2.0.0 adds post-quantum SLH-DSA keys and defaults new key
generation to them; existing Ed25519 keys and signatures keep working, and
repository consumers only execute the binary. No stored signature or running
service is changed.

Release evidence: [publisher release](https://github.com/jedisct1/minisign/releases/tag/2.0.0)
and [publisher signature](https://github.com/jedisct1/minisign/releases/download/2.0.0/minisign-2.0.0-linux.tar.gz.minisig).
