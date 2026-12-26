## Local assembly

The operator approved the two digest-pinned Sidero Labs inputs. The build
uses existing Go, archive and file utilities. To repeat the disk check, run
`bazel build //infra/images/defs/talos_nocloud:local` on a Linux x86-64
executor with user namespaces enabled.

Bazel's Linux sandbox built the amd64 NoCloud disk in a private network
namespace. The XZ stream expanded to 4,453,302,272 bytes. The GPT header
and partition array passed CRC checks, the backup GPT was present, and
the disk had EFI, BIOS, BOOT and META partitions. BOOT had an XFS signature.

The EFI partition held a unified kernel image. Its `.cmdline` selected
`talos.platform=nocloud`. Decompressing the `.initrd` section with Zstandard
showed `xen-guest-agent` version `0.4.0-g5c274e6` in the extension manifest.

## Execution constraints

The first sandbox run preserved input symlinks which broke after changing
root. Materializing extension layouts and granting the owner traversal of
temporary directories fixed extension discovery and cleanup. Two subsequent
sandbox builds produced the same compressed disk checksum.

No template was imported, VM booted, image published or live system changed.

## Standalone consumer and repository checks

Packaged the committed sources with `//tools/bzl/cmd/release_archives`
and loaded the archive with its SHA-256 integrity in a separate workspace.
The public `talos_image` rule built an ARM64 metal disk without extensions.
The XZ integrity check passed. The EFI partition contained `BOOTAA64.efi`
and an ARM64 kernel image with `talos.platform=metal`. Supplying the amd64
guest agent for ARM64 failed without producing a disk.

The OpenSpec, repository quality and buildifier suites passed, along with
semantic lint and the documentation site build.

## Toolchain resolution

The monorepo selected the Linux x86-64 imager from `toolchains.json` for
the amd64 NoCloud build. The disk matched the verified build on the same
filesystem byte for byte. The independent Talos CLI and Xen guest agent
pins are unchanged.

The archive consumer built the same ARM64 metal disk with the default,
one root module override, and separate Linux amd64 and arm64 registrations.
The override used the approved digest without the version tag. All three
builds ran on Linux x86-64 with the same disk target. Providing only an
arm64 registration left the x86-64 executor without a matching toolchain.
This checks replacement of the default set and separation of execution and
guest architectures. No arm64 executor was used.

Bazel analysis rejected an empty image, a digest embedded in the image
reference, a malformed SHA-256 digest, an unsupported platform and a
duplicate platform.

The generated OCI repository loads `package_metadata`. Exposing the
existing locked module to the imager extension resolved the missing
repository mapping without changing the monorepo lockfile.

The shared cache volume ran out of space during an uncached NoCloud build.
Moving the sandbox to the worktree allowed it to finish. Comparing builds
on the two volumes showed 36 differing bytes in XFS metadata, including
three SELinux labels. The unified kernel images were identical. The new
NoCloud disk matched the earlier standalone build on the same filesystem
byte for byte. The ARM64 metal disk matched its previous checksum as well.

## Installer

The local NoCloud consumer built an installer and a boot disk with the
same guest extension. The installer manifest, release label, architecture
and entrypoint passed the Images installer test. The disk matched its
previous checksum. Both assembly actions ran with networking blocked.

## Patch upgrades

A second registry failed the original Forgejo-only check. The shared
command tests now exercise a registry with a port, multiple control planes,
an optional CA, required extensions and failures between node upgrades.

## Containerd installer lookup

Talos downloaded the reviewed manifest but could not find the combined
tag and digest in the system store. The store listed the repository and
digest alone. The regression test checks the separate release lookup and
upgrade reference, including a registry with an explicit port.
