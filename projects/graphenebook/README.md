---
title: GrapheneBook
description: Planned GrapheneOS image for desktop computers
statuses:
  - maintenance
tags:
  - android
---

GrapheneBook targets the x86-64 Cuttlefish desktop and provides separate
builds of the generic Android system and the ARM64 GrapheneOS kernel.
For the ASUS Zenbook A14 UX3407NA, a [diagnostic USB image](#build-the-zenbook-diagnostic-usb-image)
boots a minimal environment to check the kernel and storage. On the
laptop, the display showed `Binder: ok`, `NVMe: nvme0n1` and
`GRAPHENEBOOK_READY` after booting from USB. A separate
[Android USB image](#build-the-zenbook-android-usb-image) runs ARM64
MiniDroid in RAM to test Android startup on a Zenbook kernel variant.
The experimental [ARM64 desktop USB image](#build-the-arm64-desktop-usb-image)
adds the Android framework and apps and uses the firmware display.

`BUILD.bazel` selects the products, goals and artifacts. The local rules in
`defs.bzl` build the EFI partitions, desktop disks, USB images and QEMU companion disk
as separate actions with `tools/build`. The launchers use `tools/dev`, so
changing a launcher doesn't invalidate the images.

The image, kernel and lock targets are manual. `bazel build //...`,
`bazel test //...` and `bazel fetch //...` skip both GrapheneOS checkouts
and their remote manifests. Run the lock tests below explicitly when
changing a manifest.

## Update the source lock

`repo.xml` is a native Android Repo manifest. Its `submanifest` points
to the GrapheneOS manifest repository at a specific Git commit. To change
releases, verify the [GrapheneOS release](https://grapheneos.org/releases)
tag and put its commit ID in the `revision` attribute. Build the lock to resolve the release
without editing the workspace. Run the updater to write it, then check freshness.

```sh
bazel build //projects/graphenebook:repo_lock
bazel run //projects/graphenebook:repo_lock.update
bazel test //projects/graphenebook:repo_lock_test
```

Review and commit `repo.xml` and `repo.lock.xml` together. The updater
fetches the manifest repository without downloading the OS projects. The
lock records their exact commits, paths and file mappings.

GrapheneOS publishes the [kernel manifest](https://github.com/GrapheneOS/kernel_manifest-6.18)
separately. Set the revision in `kernel.repo.xml` to the kernel manifest
commit for the same release. The name group selects only the `common`
project. Regenerate and commit `kernel.repo.lock.xml` alongside its manifest.

```sh
bazel run //projects/graphenebook:kernel_repo_lock.update
bazel test //projects/graphenebook:kernel_repo_lock_test
```

## Fetch the sources

`bazel fetch --repo=@grapheneos` requests the full locked checkout, which
requires substantial disk space and network access. The
[Repo rule](../../tools/repo/README.md) checks freshness before
synchronizing and removes Git metadata afterwards. The native child
directory `android/` becomes the root of Bazel's `checkout/` tree.

The sync requests shallow history for all projects. After verifying the
revisions, Repo applies `gsi.patch` to the generic system image definition.
It aligns Soong's package list with the release's handheld and AOSP
product makefiles. This includes GrapheneOS apps such as AppStore and
Auditor, replaces Provision with SetupWizard2, and omits QuickSearchBox
and the stock APN configuration. Recheck those lists when updating the
lock. Android compares the installed files from both definitions before
packaging the system image. The patch also matches the x86-64 board's
chained system key to the RSA-4096 test key selected by Soong.

The `absolute-out.patch` change keeps host tools out of device test
packages when Bazel supplies an absolute output directory. It also gives
Turbine and its annotation processor separate response files when long
source lists exceed the command-line threshold. The Java and Kotlin
strict dependency checks compare declared and observed jars relative
to the same source root.

## Extract ASUS Zenbook A14 firmware

On Linux x86-64, build the Snapdragon X2 Elite UX3407NA firmware
independently of the Android checkout. Bazel downloads the pinned
[ASUS board support package](https://www.asus.com/supportonly/ux3407na/helpdesk_download/)
and uses the pinned 7-Zip tool to read it without running the installer.

```sh
bazel build //projects/graphenebook:zenbook_firmware
bazel test //projects/graphenebook:zenbook_firmware_test
```

`bazel-bin/projects/graphenebook/zenbook_firmware/` contains the Linux
firmware paths for the audio and compute DSPs, Wi-Fi, Bluetooth and video
decoder. The test checks all 14 paths and SHA-256 hashes against the
verified ASUS download. The Wi-Fi board file differs from the
[community reference](https://github.com/chrispouliot/linux-zenbook-a14-arm/blob/8e68cd958a52836bcfda68710a52fa4451c6bf96/firmware-manifest.json).
Hardware compatibility remains untested. This target leaves the x86-64
desktop images unchanged.

## Compile the ARM64 kernel

On Linux x86-64, build the development kernel and check its boot header,
release string and embedded configuration.

```sh
bazel build //projects/graphenebook:kernel_arm64
bazel test //projects/graphenebook:kernel_arm64_test
```

The output is `bazel-bin/projects/graphenebook/kernel_arm64/Image`, an
uncompressed ARM64 kernel with 4 KiB pages and an EFI stub. The kernel lock
selects the [GrapheneOS 2026121000 kernel source](https://github.com/GrapheneOS/kernel_common-6.18/tree/2026121000)
([GPL-2.0 with the Linux syscall exception](https://github.com/GrapheneOS/kernel_common-6.18/blob/2026121000/COPYING)).
The build reuses
Clang, Make, Bison, Flex, M4 and `bc` from the full Android checkout, so the
first fetch can be large. Kbuild uses Bazel's OpenSSL for its certificate
tools and host Linux development headers, libraries, shell utilities and
Perl. It runs eight jobs in a Bazel sandbox without compiling Android.
Bazel caches the finished image.

Kbuild merges `arm64.config` into the upstream ARM64 `gki_defconfig`.
This development build uses C Binder and source-based module versioning.
It omits Rust and DWARF/BTF debug data. It retains KVM, SELinux,
control-flow integrity, structure randomization and module signature
enforcement. The target supplies no module signing key, module package,
Zenbook device tree or ramdisk. The x86-64 desktop and `:boot` continue
to use their pinned prebuilt kernels.

## Build the Zenbook kernel

On Linux x86-64, build both artifacts for the Snapdragon X2 Elite
Zenbook A14 UX3407NA and check their contents.

```sh
bazel build //projects/graphenebook:zenbook_kernel
bazel test //projects/graphenebook:zenbook_kernel_test
```

`bazel-bin/projects/graphenebook/zenbook_kernel/` contains the EFI-capable
`Image` and `glymur-asus-zenbook-a14-ux3407na.dtb`. The latter describes
the board for the kernel. When booted via EFI, this kernel expects
`zenbook.dtb` and `initrd.cpio` at the root of its EFI volume. The test
checks the board and SoC identifiers, PCIe and power bindings, boot
arguments and built-in drivers.

All ARM64 kernel targets share one GrapheneOS 6.18 checkout. The
[Repo extension](../../tools/repo/README.md) fetches only the upstream
files pinned in `include.MODULE.bazel`. Linux
[v7.4](https://github.com/torvalds/linux/tree/v7.4/arch/arm64/boot/dts/qcom)
provides the board description, bindings, reference clocks and PCIe PHY.
The SPMI bus, PMIC GPIO and RPMh regulator drivers come from
[v7.2](https://github.com/torvalds/linux/tree/v7.2/drivers), which supports
the power controllers using interfaces available in 6.18.
The files retain their upstream license headers. `zenbook.patch` adapts
driver registration and memory allocation to 6.18 and includes the
[v7.4 PHY register helpers](https://github.com/torvalds/linux/blob/v7.4/drivers/phy/qualcomm/phy-qcom-qmp-common.h)
in the new driver.

Both Zenbook kernels layer `zenbook.config` over `arm64.config` and
compile the DTB. They build in the clocks, power controls and PCIe
drivers needed to reach the NVMe drive. The firmware remains a separate
`:zenbook_firmware` output. These targets supply no ramdisk, Android
userspace or boot media. The USB diagnostics verify storage discovery
without mounting the internal drive.

## Build the Zenbook diagnostic USB image

On Linux x86-64, build and test the removable disk without connecting
a USB drive or compiling the Android desktop.

```sh
bazel build //projects/graphenebook:zenbook_diagnostic_usb
bazel test //projects/graphenebook:zenbook_kernel_test //projects/graphenebook:zenbook_diagnostic_usb_test
```

The output is `bazel-bin/projects/graphenebook/zenbook_diagnostic_usb.img`.
It is a raw GPT disk with one 64 MiB FAT32 EFI System Partition. Its three files
are the Zenbook kernel at `EFI/BOOT/BOOTAA64.EFI`, the board description
at `/zenbook.dtb` and the diagnostic initramfs at `/initrd.cpio`. The
kernel's EFI stub loads both files from that volume. The build uses
`gen_init_cpio` from the locked kernel to package a static ARM64
[`/init`](cmd/init/main.go) and the console device.

The image is unsigned and intended only for the UX3407NA. The EFI stub
accepts the external device tree only when UEFI Secure Boot is disabled.
To try it on hardware, write the raw image to an expendable USB drive
with a disk image writer. Verify the destination carefully because
writing the image replaces the drive's partition table. Select the USB
drive from the laptop's one-time UEFI boot menu.

Look for `GrapheneBook USB diagnostics` on the display. Init reports
the kernel, Binder control device, board model and the first NVMe
namespace detected within five seconds. `GRAPHENEBOOK_READY` means the
checks finished. Read the individual results, including any errors.
**The machine restarts 20 seconds after the checks finish.** Remove
the USB drive at restart to avoid booting it again. Init reads sysfs
and mounts BinderFS in memory. It never opens or mounts the internal
drive. The image contains no Android desktop, installer or ASUS firmware
package.

The Zenbook kernel uses `clk_ignore_unused pd_ignore_unused` to skip
late shutdown of unclaimed clocks and power domains while testing the
firmware display. This can increase power use. It also sets `panic=0`
to keep a panic from triggering an automatic restart. If the screen goes
black, a restart at the expected time is evidence that init ran. If
the restart request fails, init reports the error and stays alive.

The USB test compares all three files with the Bazel inputs. It then
replaces just the DTB in a temporary copy with a marked QEMU `virt`
device tree. ARM64 EDK2 boots that copy as read-only USB storage.
The test checks both power management messages, the model marker,
Binder and an emulated NVMe drive on the serial console. It waits for
the guest to restart. The transcript is available at
`bazel-testlogs/projects/graphenebook/zenbook_diagnostic_usb_test/test.outputs/serial.log`.
This exercises EFI file loading and the initramfs. QEMU uses its own
virtual display, PCIe controller and SSD.

## Build the Zenbook Android USB image

This development image starts Android's native services on ARM64. It
has no graphical desktop, app framework or installer. The x86-64
Cuttlefish desktop remains a separate build.

On Linux x86-64, use an existing scratch directory and keep the same
absolute path across builds. The test builds the disk and boots a copy
in QEMU without needing a physical USB drive.

```sh
bazel test \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:zenbook_android_usb_test
```

To build just the disk, use `bazel build` with the same options and
`//projects/graphenebook:zenbook_android_usb`. The output is
`bazel-bin/projects/graphenebook/zenbook_android_usb.img`.

`:minidroid_arm64` builds `ramdisk.img`, `system.img` and `vendor.img`
from the locked checkout using `aosp_cf_arm64_minidroid-trunk_staging-userdebug`.
EFI loads all three into RAM inside `/initrd.cpio`. The
[`/ramboot` launcher](cmd/ramboot/main.go) attaches the system and vendor
images to read-only loop devices and executes Android's `/init`. Android
mounts them using [fstab.zenbook](fstab.zenbook). This development
path skips Android Verified Boot. MiniDroid keeps
`/data` in RAM. Boot requires no Linux USB storage driver and mounts
no internal disk. Changes disappear at power-off.

The UX3407NA reserves the PMIC alarm outside Linux (`qcom,no-alarm`).
Without an alarm-capable clock, Android init aborts when it creates
the GrapheneOS auto-reboot timer. Both Android USB kernels
use [minidroid.config](minidroid.config) to supply Linux's software
RTC. **The software clock cannot wake the laptop from suspend.**
The variant omits the PL031 driver so QEMU's emulated RTC cannot mask
the missing alarm. The USB test checks which clock registered.

For the UX3407NA, follow the [diagnostic USB instructions](#build-the-zenbook-diagnostic-usb-image)
for the unsigned image, substituting `zenbook_android_usb.img`. Look
for **`GRAPHENEBOOK_ANDROID_READY`** on the display. MiniDroid stays
running after startup. The diagnostic image is the one that prints
`GRAPHENEBOOK_READY` and restarts automatically.

The [board script](cmd/ramboot/init.zenbook.rc) imports MiniDroid's
startup script and stops the virtual serial logger that expects
Cuttlefish's `/dev/hvc2`. MiniDroid prints `VIRTUAL_DEVICE_BOOT_COMPLETED`
before the Android log daemon is necessarily ready. The board script
waits for Android boot completion, a running service manager, a ready
log daemon and a stopped serial logger before printing the final marker.
In QEMU, `logd` can fail its first start before the runtime APEX is
available. Android retries it. The log also shows SELinux denials for
relabeling the loop devices and a missing virtual network interface.

The QEMU test substitutes a virtual device tree as in the diagnostic
test. It checks both stages of Android init, the mounts, SELinux policy
loading, APEX activation and the boot messages. It saves the log under
`bazel-testlogs/projects/graphenebook/zenbook_android_usb_test/test.outputs/serial.log`.
The Zenbook's physical display and peripherals need a separate hardware test.

## Build the ARM64 desktop USB image

The experimental `:zenbook_desktop_usb` target combines the Zenbook
kernel and device tree with the GrapheneOS desktop for a RAM-only boot.
Android draws on the display configured by EFI. The UX3407NA reached
Location services with a clear display and working keyboard and touchpad.
The rest of setup still needs a hardware test.
This unsigned development image uses software keys and skips Android
Verified Boot. It has no installer or persistent user storage.

To get the pinned 2.31 GiB image without checking out GrapheneOS, run

```sh
bazel build //projects/graphenebook:zenbook_desktop_usb_prebuilt
```

The portable disk appears at
`bazel-bin/projects/graphenebook/prebuilt/zenbook_desktop_usb.img`.
Bazel verifies its SHA-256 digest. A cache miss requires
[repository bucket access](../../tools/rclone/README.md#read-from-the-repository-bucket).
`bazel fetch //...` skips this manual target. Bare `bazel fetch` and
`bazel fetch --all` can download the image and both GrapheneOS source trees.

### Build from source

On Linux x86-64, create a scratch directory on a volume with room for
the Android build. Keep its absolute path across builds.

```sh
bazel test \
  --//tools/soong:jobs=12 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:zenbook_desktop_kernel_test \
  //projects/graphenebook:desktop_arm64_test \
  //projects/graphenebook:zenbook_desktop_usb_test
```

For just the disk, use `bazel build` with the same options and
`//projects/graphenebook:zenbook_desktop_usb`. The output is
`bazel-bin/projects/graphenebook/zenbook_desktop_usb.img`.

- `:desktop_arm64` builds `aosp_cf_arm64_desktop-trunk_staging-userdebug`.
  The [product patch](arm64-desktop.patch) combines the locked ARM64-only
  Cuttlefish board with the shared desktop configuration. Its test checks
  the ARM64 executable, framework, SystemUI, launcher, Setup Wizard,
  Auditor and App Store.
  The USB product uses Android's example sensor service. It omits
  Cuttlefish's virtual lights, OEM lock, Bluetooth, Thread and UWB
  services, which depend on its host or virtual devices.
  The Zenbook kernel omits BPF Type Format (BTF) metadata. For this
  product, Soong compiles the network program's TCP option helper as a
  static function so the kernel can verify its arguments at each call.
- `:zenbook_desktop_kernel` enables extended attributes and POSIX ACLs
  on tmpfs. Android uses them for user identifiers and media directory
  permissions on the volatile `/data` filesystem. The kernel also adds
  a virtual KMS device and a system DMA buffer heap.
  VKMS registers first as `card0`. The firmware display uses simpledrm
  on `card1`. Linux retires the early EFI console when `tty0` takes
  over. The desktop maps the console to the virtual `fb0` so it
  cannot write boot messages over Android on `fb1`. The
  [board init script](cmd/ramboot/init.desktop.rc) selects `card1` for
  Android's DRM hardware composer before it starts. This boot path
  expects both devices in that order.
  The simpledrm primary plane accepts Android's RGBA and RGBX buffers
  for 32-bit RGB or BGR firmware displays. The kernel copies the updated
  regions, swapping red and blue when needed. The firmware mode stays
  fixed. Native Snapdragon modesetting and GPU acceleration remain
  separate work.
  The desktop kernel enables the VKMS render node, `/dev/dri/renderD128`.
  MiniGBM runs inside each app to import graphics buffers. Apps can
  use this node while SELinux restricts access to the primary display
  card. The graphics allocator retains its separate device permissions.
  On the UX3407NA the firmware keeps the panel running until Linux
  turns off its unclaimed supply, `VREG_EDP_3P3`. The desktop boot
  configuration sets `regulator_ignore_unused` to preserve the display
  until a panel driver can take over. Leaving other unused supplies
  powered can increase power consumption.
  The keyboard on I²C19 and touchpad on I²C0 use HID over I²C.
  The kernel includes the Qualcomm GENI I²C controller, GPI DMA and
  device-tree HID drivers. Both buses rely on firmware initialization.
- [The USB boot configuration](desktop.bootconfig) sets
  `androidboot.graphenebook.software_ui=1` and skips graphics driver
  preload. On this userdebug boot, ordinary app windows and the SystemUI
  wallpapers use Android's software canvas. Launcher uses software
  bitmaps for icon shadows and cached icons. This avoids SwiftShader's
  JIT in those drawing paths while preserving GrapheneOS executable-memory
  restrictions. On a software canvas, SystemUI draws the screen without
  the unlock ripple because its shader requires hardware acceleration.
  ANGLE and SwiftShader remain available to the compositor.
  Apps that directly request GPU rendering can still fail.
- `:zenbook_desktop_usb` packages the kernel and eight read-only EROFS
  partitions. The launcher and Android init use the same vendor fstab.
  The RAM image has no A/B slots or writable `misc` partition. Its boot
  configuration omits the boot-control service so storage initialization
  can finish without waiting for slot information.
  The EFI firmware loads the entire initrd before Linux starts, so it
  must fit in one FAT32 file and in contiguous memory.

Kernel and device tree edits rebuild the kernel and USB packaging
independently of the Android product. A changed Android source lock or
patch reruns Soong. With the same worker directory and configuration,
Ninja can reuse intermediates across Bazel restarts.

The QEMU test boots a copy through ARM64 EFI with a virtual device tree.
Only that tree requests the PL011 serial console. The test checks that
Android detects a USB keyboard and mouse. QEMU does not emulate the
Zenbook's I²C controllers.
The [startup script](cmd/ramboot/init.desktop.rc) prints
`GRAPHENEBOOK_DESKTOP_ZYGOTE_STARTED` when the framework runtime starts.
`GRAPHENEBOOK_DESKTOP_READY` requires Android boot completion with Zygote
and SurfaceFlinger running and Cuttlefish's serial logger stopped.
The test checks that Linux skipped unused regulator cleanup. It opens
the render node from the userdebug console with SELinux enforcing and
rejects UI thread denials on the primary card. After
`GRAPHENEBOOK_RENDER_READY`, it checks the crash log and requires a
visible, drawn Setup Wizard window twice, five seconds apart. The
`GRAPHENEBOOK_SETUP_DRAWN` marker confirms that first window. The test
also captures QEMU's EFI framebuffer through the monitor and checks for
the welcome screen's light background, dark text and blue button.
It presses Next on the welcome and Location services screens.
`GRAPHENEBOOK_LOCK_PICKER` confirms the screen-lock picker opened and
Back returned to Location services. The test reopens the picker, confirms
the choice to skip the lock, skips data restore and presses Start.
It waits 20 seconds after the launcher takes focus, then checks both
setup flags, launcher focus and the crash log before printing
`GRAPHENEBOOK_HOME_READY`.
See `serial.log` and `firmware.png` under
`bazel-testlogs/projects/graphenebook/zenbook_desktop_usb_test/test.outputs/`.

On the Zenbook, boot the USB from the firmware boot menu. The last
message may be `bootconsole [efifb0] disabled`. The screen can stay
there or go black while Android starts. At the GrapheneOS welcome screen,
check that no console text returns. Press Tab to move focus, move the
pointer with the touchpad and click Next. After Location services,
the desktop offers a PIN or password directly when Android reports no
face or fingerprint sensor. To continue without a lock, select Not now
and confirm Skip anyway. On Restore apps & data, select Skip. Press
Start on the final screen. The first interactive administrator finishes
both device and user setup because Android runs the system user in the
background. The USB image uses RAM for user data, so any setup progress
disappears on reboot.

## Build the Soong host commands

On Linux x86-64, run the following targets explicitly. Both use the full
locked checkout above. Wildcard builds and tests skip them.

```sh
bazel build //projects/graphenebook:bootstrap
bazel test //projects/graphenebook:bootstrap_test
```

The [Soong worker](../../tools/soong/README.md) calls the release's
Microfactory library with its bundled Go compiler. It writes `soong_ui`,
`mk2rbc`, `rbcrun` and `release-config` under
`bazel-bin/projects/graphenebook/bootstrap/`. The smoke test checks the
command interfaces and evaluates a Starlark expression with `rbcrun`.
This stage stops before Blueprint and the Android image build.

When updating the release, check the command map against
`build/soong/soong_ui.bash` and the source paths against
`build/soong/scripts/microfactory.bash`.

## Build the Soong graph generator

```sh
bazel build //projects/graphenebook:soong_build
bazel test //projects/graphenebook:soong_build_test
```

These manual targets use the same locked checkout on Linux x86-64.
Blueprint reads the declared Android build definitions and generates
the bootstrap graph. Ninja builds
`bazel-bin/projects/graphenebook/soong_build/host/linux-x86/bin/soong_build`.
The test starts the executable and checks for core, AIDL, HIDL and XSDC
plugin symbols. This stage does not generate a product graph or image.

Android discovers plugins in the complete checkout, including sources
inside nested Bazel packages. Check the plugin inputs and the release's
Go workspace when updating the source lock.

## Build the Cuttlefish desktop

The desktop targets select `aosp_cf_x86_64_desktop-trunk_staging-userdebug`.
Start with the graph test on Linux x86-64. It builds the host tools and
generates the combined Soong and Kati graph without compiling the images.

```sh
bazel test //projects/graphenebook:desktop_graph_test
```

The test checks the image goals and output files, GrapheneOS apps, vendor
SELinux policy and the desktop fstab in both the vendor image and first-stage
ramdisk. Run `bazel build //projects/graphenebook:desktop_graph`
to inspect the graph under `bazel-bin/projects/graphenebook/desktop_graph/out/`.
The upstream product allows missing dependencies, so a successful graph
check does not guarantee a completed build or boot.

To compile the images, use an existing local directory with space for
a separate Android build. Reuse its absolute path across restarts.

```sh
bazel build \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:desktop
```

The desktop build runs its own graph generation. Bazel publishes the files
listed in Android's `device/google/cuttlefish/required_images` under
`bazel-bin/projects/graphenebook/desktop/target/product/vsoc_x86_64_only/`.
`super.img` contains the system and vendor partitions. The remaining files
provide boot and ramdisk images, verified boot metadata, user data and
`android-info.txt`. These guest images require a Cuttlefish host environment.

### Missing `desktop_init_dev_config` during boot

Early in each boot, Android's `init` tries to start the one-shot
`init_dev_config` service before `apexd-bootstrap` activates core Android
modules (APEX packages). The helper can set device-specific properties
and select which APEX packages to activate.

The pinned desktop product sets `ro.vendor.init_dev_config.path` to
`/vendor/bin/desktop_init_dev_config`, but the image build plan has no
step to install it. If the file is absent, `init` logs
`Cannot find '/vendor/bin/desktop_init_dev_config'` and continues to the
next command. The pinned development image completed APEX activation and
booted to the desktop with this warning.

## Build the raw desktop disk

On Linux x86-64, use the same Soong state directory as the
[desktop build](#build-the-cuttlefish-desktop). Both commands depend
on the full desktop images.

```sh
bazel build \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:disk
bazel test \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:disk_test
```

The output is `bazel-bin/projects/graphenebook/graphenebook.img`, a raw GPT
disk with the 19 partitions in Cuttlefish's Android EFI layout. The
[EFI System Partition](#build-the-x86-64-efi-system-partition) comes first.
Both slots use the desktop boot images and verified boot metadata.
`misc` and `metadata` start empty. The builder expands `super.img` and
`userdata.img` with the pinned `simg2img` and leaves the inputs intact.

The pinned build has a logical size of 16.35 GiB. Zero regions can use
less space on disk, but caches and copies may allocate the full size.
Use a writable copy for experiments. The disk test checks the partition
layout and contents. For a direct firmware boot, use the
[QEMU launcher](#boot-the-desktop-in-qemu) with both disks.

Run `bazel test //projects/graphenebook/tools/build:build_test` to check GPT
checksums and sparse conversion with small fixtures without building Android.

## Boot the desktop in QEMU

On Linux x86-64, use a host with access to `/dev/kvm`, `qemu-system-x86_64`
with `virtio-gpu-rutabaga-pci`, and Mesa's Lavapipe Vulkan driver. Windowed
mode uses QEMU's SDL display. Reuse the
[desktop build](#build-the-cuttlefish-desktop) worker settings.

```sh
bazel run \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:qemu
```

The VM uses four virtual CPUs and 6 GiB of RAM. It boots into GrapheneOS
setup with a serial console in the terminal. Add `-- --headless` for the
console alone. This is automatic without a graphical display. Press Enter
at the console and run `getprop sys.boot_completed` to check for `1`.
Run `reboot -p` to shut down. QEMU discards writes to both disks on exit.
This launch is offline and leaves setup to you. Use the
[Cuttlefish launcher](#run-the-development-desktop) for automatic setup,
networking and ADB.

The pinned U-Boot firmware reads the EFI loader from `:disk` and the
instance settings from `:persistent_disk`. Build or test the companion
without compiling Android or building the Cuttlefish host package.

```sh
bazel build //projects/graphenebook:persistent_disk
bazel test //projects/graphenebook:persistent_disk_test
```

`bazel-bin/projects/graphenebook/persistent.img` contains the U-Boot
environment, verified boot metadata, a blank factory reset protection
partition and Android bootconfig. The test verifies both signed partitions
against the pinned public development key. Anyone can sign with the
published test key. A green boot state here only checks the development
chain.

The launcher supplies the two disk PCI addresses used in bootconfig,
answers the guest's OEM lock and sensor discovery requests, and uses the
locked checkout's Rutabaga and gfxstream libraries for graphics. It reports
a locked virtual device with no physical sensors.

## Test PC boot media in QEMU

Run `:qemu_pc` to open the UEFI shell on a Q35 PC with a blank 64 GiB
NVMe drive. This profile uses OVMF from the pinned checkout and skips
Android compilation. On Linux x86-64 it needs KVM and `qemu-system-x86_64`
with user-mode networking. The VM has four CPUs, 6 GiB of RAM, VGA,
a USB keyboard and tablet on xHCI, and an isolated Intel E1000E adapter.

```sh
bazel run //projects/graphenebook:qemu_pc
bazel run //projects/graphenebook:qemu_pc -- --headless
```

By default QEMU opens an SDL window when a display is available. The
serial console also works in the terminal. At `Shell>`, use `map` for
storage, `pci` and `devices` for hardware, and `reset -s` to power off.

Pass absolute paths to raw image files. `--disk` replaces the blank NVMe
drive. `--usb` attaches read-only boot media and takes priority over NVMe.
QEMU discards disk writes and firmware settings when the VM exits.

```sh
bazel run //projects/graphenebook:qemu_pc -- --usb /absolute/path/to/boot.img
bazel run //projects/graphenebook:qemu_pc -- --disk "$PWD/bazel-bin/projects/graphenebook/graphenebook.img"
```

The second command requires the [raw desktop disk](#build-the-raw-desktop-disk).
The EFI loader reports an unlocked, orange boot state and continues to
Linux. The standard disk has no serial console after this handoff on Q35.
For GrapheneOS setup on Q35, use the [single-disk launcher](#boot-android-from-one-nvme-disk).

### Boot Android from one NVMe disk

Run `:qemu_pc_android` to build `:pc_disk` and boot into GrapheneOS
setup with OVMF and one NVMe drive. Use the same worker settings as the
desktop and the [QEMU graphics prerequisites](#boot-the-desktop-in-qemu).
This profile keeps the PC's USB input and isolated Ethernet. It replaces
VGA with the virtual GPU and adds the guest control channels used by
`:qemu`. No companion disk or Cuttlefish host services are required.

```sh
bazel run \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:qemu_pc_android
```

Add `-- --headless` for the serial console alone. Press Enter and run
`getprop sys.boot_completed` to check for `1`. Run `reboot -p` to shut
down. QEMU discards disk writes and firmware settings on exit.

To build just the raw GPT disk, use `bazel build` with the same flags
and target `//projects/graphenebook:pc_disk`. The output is
`bazel-bin/projects/graphenebook/graphenebook-pc.img`. This is a Q35
development image. Physical PCs and Secure Boot are untested.

The PC EFI partition (`:pc_esp`) starts `efi/boot.c` as `BOOTX64.EFI`.
It copies OVMF's ACPI root pointer to a reserved page in low memory
where Linux can discover it through the extended BIOS data area.
It then starts the original Android bootloader as `GBL.EFI` on the same
partition. Look for `ACPI: RSDP` and `RTC can wake` on the console.
GrapheneOS needs the wake alarm to finish startup.

Both slots enable the serial console and put the settings from
`qemu.bootconfig` on the kernel command line. Each boot slot identifies
its own GPT partition with `androidboot.boot_part_uuid`, so Android can
find `super` even if the NVMe controller moves to a different PCI slot.

The builder signs both copies of `boot.img` with the desktop development
key. The shared settings must be plain, unquoted `androidboot.*` assignments,
one per line. The complete command line must fit in 1,535 bytes. Use
`:pc_esp_test` to check both EFI applications, `:pc_disk_test` to check
the settings against the GPT and
`:pc_disk_boot_a_test` and `:pc_disk_boot_b_test` to verify the signatures
and original kernel payload.

### Enter Fastboot over TCP

Use the [single-disk PC image](#boot-android-from-one-nvme-disk) or the
[raw desktop disk](#build-the-raw-desktop-disk) to start the
Generic Bootloader (GBL) before Linux boots. The launcher sends `f` at
the serial prompt and prints `Fastboot ready at tcp:127.0.0.1:5554`.

```sh
bazel run //projects/graphenebook:qemu_pc -- --headless --fastboot \
  --disk "$PWD/bazel-bin/projects/graphenebook/graphenebook.img"
```

In another terminal, use Android's `fastboot` client. The pinned GBL
reports `gbl.15656496` and answers `no` for `is-userspace`.

```sh
fastboot -s tcp:127.0.0.1:5554 getvar version-bootloader
fastboot -s tcp:127.0.0.1:5554 getvar is-userspace
fastboot -s tcp:127.0.0.1:5554 getvar partition-size:boot_a
```

Use `--fastboot=15554` to choose another port or `--fastboot=0` to
allocate a free one. Use the printed address with `-s`. Any local user
can connect while the port is open. To test read-only USB boot, replace
`--disk` with `--usb`.

Run `fastboot -s tcp:127.0.0.1:5554 continue` to close the listener and
resume the [normal PC boot](#diagnose-a-pc-reset). Ctrl+C in the launcher
or a Fastboot reboot stops this VM and discards disk writes.

This mode needs unprivileged user and network namespaces, `ip` from
iproute2, `/dev/net/tun` and IPv6. The launcher relays one connection at
a time from host loopback to GBL's link-local address on a private TAP.
The guest has no external route. Ordinary PC launches open no listener.

### Diagnose a PC reset

Build `:serial_disk` with the same worker settings as the desktop build.
It reuses the desktop images and adds early and normal COM1 logging to
both boot slots. The builder verifies the original boot image and signs
the copy with the same public development key. The kernel, Android build
properties and rollback index stay unchanged. OVMF still lacks the Android
verification protocol used by the Cuttlefish firmware.

```sh
bazel build \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:serial_disk
bazel run //projects/graphenebook:qemu_pc -- --headless \
  --disk "$PWD/bazel-bin/projects/graphenebook/graphenebook-serial.img"
```

Look for `earlycon: uart8250` and `console [ttyS0] enabled` in the
terminal. On the pinned desktop, Linux detects all 19 NVMe partitions.
Android's first-stage `init` cannot select a default filesystem mount
table (`fstab`). It exits and the kernel panics. QEMU exits on guest reset
and can return status zero even after this failure.

The working two-disk profile supplies `androidboot.fstab_suffix` and boot
device paths through its companion disk. The [single-disk PC image](#boot-android-from-one-nvme-disk)
provides the same mount table selection and uses the boot partition UUID
for device discovery.

## Build the Cuttlefish host package

On Linux x86-64, build the host tools from the same locked checkout and
desktop product as the guest images. The `hosttar` goal builds the tools
independently of the images. It uses a separate directory for intermediates
under the same worker state directory.

```sh
bazel build \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:cuttlefish_host
```

The archive is at
`bazel-bin/projects/graphenebook/cuttlefish_host/host/linux-x86/cvd-host_package.tar.gz`.
Run `bazel test //projects/graphenebook:cuttlefish_host_test` with the same
worker and job options to extract the archive, check the launcher and
desktop input configuration, and run `crosvm version` and `adb version`.

## Run the development desktop

On Linux x86-64, use a host with access to `/dev/kvm`, unprivileged user
namespaces, Bubblewrap (`bwrap`), GNU tar and GNU cp. The default networked
launch also needs `pasta`, `ip` from iproute2, access to `/dev/net/tun`
and an IPv4 nameserver in `/etc/resolv.conf`. On a Wayland desktop
the launcher opens the bundled Cuttlefish WebRTC viewer in a fresh Firefox
profile. Install Firefox on the host for this mode. With no Wayland
display the launcher opens an ADB shell.

```sh
bazel run //projects/graphenebook:run
bazel run //projects/graphenebook:run -- --offline
```

The manual target builds both `:desktop` and `:cuttlefish_host`. Supply the
same Soong worker and job options as for the builds above to reuse local
intermediates. The first build can take hours. Each launch needs several
GiB of working space under `out/graphenebook/` and allocates four virtual
CPUs and 6 GiB of guest memory.

### Session lifecycle

The launcher unpacks the host archive and makes writable copies of the
images. It uses ADB to set up Android even when you use Firefox. Before
opening the client it waits for the home screen to have focus and, in
online mode, for Android to select a default network.

![From staging the Bazel outputs to booting Android, provisioning over ADB, opening the client and removing the session on exit.](assets/dev-run.svg)

Close the viewer or exit the shell to stop the VM and discard its data.
The original images and host archive remain available for the next run.

Host Lavapipe with Skia OpenGL avoids crashes in guest SwiftShader and
the default Vulkan renderer. On this desktop the first interactive user
is separate from Android's system user. The launcher marks the device
and that user as set up, then restarts the GrapheneOS wizard to reach
Home without a PIN or biometric enrollment. This unlocked `userdebug`
session uses test keys. Keep personal data out of it.

### Run a custom client

To run a different client inside the session, pass the command after
`--`. For example, start Settings from the shell and check provisioning.

```sh
bazel run //projects/graphenebook:run -- adb shell
am start -W -a android.settings.SETTINGS
settings get global device_provisioned
settings --user current get secure user_setup_complete
exit
```

To save a screenshot of a fresh desktop after setup, run the following
from the workspace root.

```sh
mkdir -p out/graphenebook
bazel run //projects/graphenebook:run -- adb exec-out screencap -p > out/graphenebook/desktop.png
```

### Session networking

Firefox connects to the Cuttlefish WebRTC server inside the private
network namespace. The browser inside Android uses the guest's own
Ethernet connection to load websites.

![Firefox and ADB reach the guest through Cuttlefish. The viewer and guest use separate pasta connections for outbound IPv4.](assets/dev-network.svg)

The viewer and Android can reach IPv4 destinations accessible to the
host. Two `pasta` processes provide outbound access with port forwarding
disabled. The launcher creates the TAP devices and bridge inside the
session. No system Cuttlefish service or host network configuration is
required.

The desktop reserves `eth1` for restricted networks. During setup the
launcher uses the guest's `su` to rename that interface to `eth2` so
Android requests a DHCP lease and makes Ethernet available to apps.

For an isolated session, pass `--offline` before the optional command,
for example `bazel run //projects/graphenebook:run -- --offline adb shell`.
This mode needs neither `pasta` nor a TUN device. It uses text labels
for common controls because Cuttlefish loads its icon font online.
The disposable Firefox profile allows simulated microphone input in
offline mode so WebRTC can use loopback without a default route.
Neither mode exposes the host microphone, camera or browser profile.

## Run the Cuttlefish CLI

On Linux x86-64, run the [shared Cuttlefish client](../../tools/cvd/README.md)
without fetching Android or building the images.

```sh
bazel run //projects/graphenebook:cvd -- version
bazel run //projects/graphenebook:cvd -- help
bazel test --sandbox_tmpfs_path=/var/tmp //projects/graphenebook:cvd_test
```

The client uses `/var/tmp/cvd` even for help. The test uses a temporary
mount to isolate its state. Bazel leaves the system installation unchanged.
For a conventional system installation, follow the
[Cuttlefish host setup](https://source.android.com/docs/devices/cuttlefish/get-started).
Running the host archive's `bin/launch_cvd` directly still requires
`/usr/bin/cvd` on the host.

## Generate the generic Android product graph

```sh
bazel build //projects/graphenebook:graph
bazel test //projects/graphenebook:graph_test
```

These manual Linux x86-64 targets use the full locked checkout and the
[Soong platform tools](../../tools/soong/README.md#export-a-product-graph).
The generic `aosp_x86_64-trunk_staging-eng` product lets us inspect the
build before choosing desktop hardware. Soong and Kati generate the graph
without compiling the image.

Start in `bazel-bin/projects/graphenebook/graph/` and inspect
`out/combined-aosp_x86_64.ninja`. The test uses the release's Ninja to
load the exported graph and query the `systemimage` target. Building that
target still requires the source checkout and private build intermediates.

## Build the x86-64 Generic System Image

```sh
bazel test \
  --//tools/soong:jobs=8 \
  --worker_max_instances=SoongIncremental=1 \
  --worker_extra_flag=SoongIncremental=--state-dir=/absolute/path/to/scratch \
  //projects/graphenebook:image_test
```

The manual image target runs the full Android driver for `systemimage`
and `vbmetaimage` using the same product and locked sources as the graph.
It generates its own build graph, so you can run it directly. Give the
[Soong worker](../../tools/soong/README.md#incremental-development) a
dedicated, existing directory with room for the Android build. Use the same
absolute path after a restart to resume with the previous Ninja intermediates.
Use `bazel build` with the same options and `//projects/graphenebook:image`
to skip image verification. GrapheneBook sets a
32 GiB soft Go memory limit for product analysis. Native tools, Ninja
and the rest of the build require additional memory.

Bazel publishes both files under
`bazel-bin/projects/graphenebook/image/target/product/generic_x86_64/`.
The smoke test checks the ext4 signature in `system.img` and the Android
Verified Boot header in `vbmeta.img`. It uses the checkout's AVB tool
with Python 3 and OpenSSL to verify the embedded signatures, the chained
system key and the system hash tree. It does not establish a trusted root
or boot the image.

The pinned generic product disables `vendor.img`. These development
images use Android test keys and require a compatible boot and vendor
environment. The [desktop disk](#build-the-raw-desktop-disk) uses the
Cuttlefish desktop product.

## Build the x86-64 EFI System Partition

On Linux x86-64, build and check the EFI System Partition (ESP) separately
from the desktop images.

```sh
bazel build //projects/graphenebook:esp
bazel test //projects/graphenebook:esp_test
```

The output is `bazel-bin/projects/graphenebook/android_esp.img`, a 16 MiB
FAT16 partition image matching the Cuttlefish board configuration. It
contains Android's Generic Bootloader at `EFI/BOOT/BOOTX64.EFI` and
`prebuilt-info.txt` in the same directory. The test reads both files
back and compares them with the locked Android inputs.

The first build needs the full [source checkout](#fetch-the-sources).
Bazel uses the pinned Cuttlefish `mtools` to write the partition without
mounting it or running Soong. The [disk target](#build-the-raw-desktop-disk)
combines it with the Android partitions.

## Build the x86-64 boot image

On Linux x86-64, build the kernel partition independently of Soong.

```sh
bazel build //projects/graphenebook:boot
bazel test //projects/graphenebook:boot_test
```

The boot target uses Android's `mkbootimg` to package the 6.18 kernel
selected by the locked Goldfish emulator configuration. Bazel tracks the
prebuilt and packaging tools directly. The first fetch still requires the
Repo checkout. Building the boot image does not compile Android or the kernel.

The unsigned version 4 image is at `bazel-bin/projects/graphenebook/boot.img`.
The test uses Android's `unpack_bootimg` and compares the extracted kernel
byte for byte with the prebuilt. To extract it for QEMU, run
`bazel build //projects/graphenebook:unpack_boot` and pass
`bazel-bin/projects/graphenebook/unpacked/kernel` to `-kernel`.

The boot partition contains no ramdisk. Booting the system image also
requires first-stage Android init, matching storage modules, a partition
map and a compatible vendor environment.
