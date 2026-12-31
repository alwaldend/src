## 1. ARM64 desktop

- [x] 1.1 Add checks for the installed desktop runtime, launcher, SystemUI and GrapheneOS apps.
- [x] 1.2 Register the ARM64 desktop product and verify the Soong product configuration.
- [x] 1.3 Finish the full build and run the installed product checks.

## 2. USB boot

- [x] 2.1 Test desktop boot milestones separately from MiniDroid and the diagnostic image.
- [x] 2.2 Add the kernel, USB packaging and volatile storage for the desktop product.
- [x] 2.3 Boot the finished ARM64 image through EFI in QEMU and check graphics startup.

## Verification

The pinned Bazel patch engine reproduced the ARM64 product inputs on
`vsoc_arm64_only`. The builder used the same patch and checkout identity.
The first full build completed 178,730 Ninja actions. The product test
verified the ARM64 runtime, framework, desktop launcher and GrapheneOS
apps. Negative checks rejected an x86-64 executable and MiniDroid's
native readiness signal.

The RAM boot omits the A/B service and host-dependent virtual lights,
uses Android's example sensors and compiles the network BPF helper
locally for the kernel without BTF. The allocator opened the VKMS
card with SELinux enforcing. Without tmpfs extended attributes,
`getxattr` failed with `EOPNOTSUPP` while Android prepared user storage.
Enabling tmpfs ACLs also enabled extended attributes and let Android
reach boot completion.

The UX3407NA console went black as Linux disabled `VREG_EDP_3P3`.
The updated image skipped regulator cleanup in QEMU. The ARM64 EFI
test reached `GRAPHENEBOOK_DESKTOP_READY` with Zygote and SurfaceFlinger
running and the serial logger stopped. With a virtual EFI framebuffer
the kernel registered VKMS on `fb0` and SimpleDRM on `fb1`. A longer
diagnostic boot showed Settings, Launcher and SystemUI rendering
failures after Android started. The physical panel still needs a
hardware check and a driver for desktop output.
