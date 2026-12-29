## 1. Runtime credentials

- [x] 1.1 Test two seeds for freshness, permissions and final settings.
- [x] 1.2 Wire the cached disk and private seed into the launcher.
- [x] 1.3 Verify the actual boot sources, API, graphics and cleanup.

## Verification

The previous guest failed the new check for both configuration sources.
The seed test confirmed owner-only permissions, fresh machine tokens,
both device rules, the hostname and an untainted control plane. The boot
test confirmed the CIDATA seed on `/dev/vdb`, embedded and NoCloud sources,
VirtIO graphics, `desktop-qemu` and a healthy Talos API. Invalid input
failed without leaving a guest directory.

Two consecutive headless launches used the same compressed disk and
different machine tokens. Each launch removed its private seed and
writable 32 GiB disk on exit. The cached image checksum was unchanged.
