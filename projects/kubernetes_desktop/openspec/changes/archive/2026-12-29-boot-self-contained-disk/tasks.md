## 1. Single disk boot

- [x] 1.1 Cover embedded acquisition and cleanup in the real boot test.
- [x] 1.2 Replace the seed with the project disk builder and document private export.
- [x] 1.3 Boot an exported disk directly in QEMU with no other drives.

## Verification

The new boot test failed on the previous disk when it detected the
separate NoCloud drive. The configured disk then passed the test.

Booting the exported raw file directly with one VirtIO disk showed
`embedded` as the configuration source, the hostname `desktop-qemu`,
VirtIO graphics and a successful Talos API health check. The dashboard
showed a control plane at `10.0.2.15`. The cluster was unbootstrapped.
The launcher also restored the terminal and removed its disk on SIGTERM.
The generated configuration included both desktop device rules and no
control plane scheduling taint. The launcher used a private `TMPDIR`
on an executable filesystem.
