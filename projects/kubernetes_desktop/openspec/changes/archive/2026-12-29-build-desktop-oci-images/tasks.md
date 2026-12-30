## 1. Build both images

- [x] 1.1 Cover the expected OCI layouts and Talos conversion.
- [x] 1.2 Lock Ubuntu inputs and build the shared runtime.
- [x] 1.3 Assemble GNOME and Firefox, including required setup and permissions.

## 2. Integrate and verify

- [x] 2.1 Replace the Podman path with a separate OCI cache adapter and update documentation.
- [x] 2.2 Verify declared inputs, sharing, cache digests and both images in QEMU.

## Evidence

- Both OCI layouts include the shared runtime. The Talos references matched the OCI manifest digests, and every copied blob passed its SHA-256 check.
- All 479 desktop archive versions and hashes matched the signed Ubuntu snapshot indexes.
- In QEMU, GNOME Settings opened Firefox in a non-root pod. After a normal close the new pod reopened the same profile database. A verified HTTPS request from the pod to `example.com` returned HTTP 200.
- Reapplying a changed GNOME image replaced the session. The new systemd session reported no failed services.
