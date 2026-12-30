## 1. Launch the guest and applications

- [x] 1.1 Cover the KVM default and keep TCG selectable.
- [x] 1.2 Test and implement the labeled catalog, safe desktop entries and on-demand Jobs.
- [x] 1.3 Build Settings and standalone Firefox, pin both local images and share the socket.

## 2. Verify integration

- [x] 2.1 Check the rendered manifests, desktop entries, browser lifecycle and reapply in QEMU.
- [x] 2.2 Document the trusted components, host requirements and prototype limits.
- [x] 2.3 Cover relaunches and stale sockets, check image name collisions and update the project landing page.
- [x] 2.4 Reuse the Firefox profile across pod lifetimes until QEMU exits.
- [x] 2.5 Cover simultaneous activation, pending template updates and actual database use after pod replacement.

## Evidence

- The isolated KVM boot reached the Talos API. The software profile selects the emulated CPU.
- The connected guest displayed GNOME Settings and launched Firefox from Apps → Firefox → Open.
- Firefox used UID 1000, the same Wayland socket inode, no effective capabilities and no mounted token.
- Closing Firefox removed its Job and pod. Toggling the catalog label with the deploy target retired and restored the launcher without replacing GNOME. Launching from Activities created a fresh pod.
- A second activation kept the running browser pod. After a normal window close, a new pod reopened the same Firefox database on the guest disk. A test file and the database inode survived.
