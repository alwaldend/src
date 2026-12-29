## 1. Configure the launcher

- [x] 1.1 Exercise custom hardware, address, patch order and invalid settings.
- [x] 1.2 Load QEMU settings and propagate the first lease to the Talos generator.
- [x] 1.3 Stage the patch inputs and apply them in the order specified by Talos.

## 2. Verify the guest

- [x] 2.1 Document how to customize a launch and verify both valid and rejected configurations.
- [x] 2.2 Boot QEMU and confirm the disk remains independent of the settings.

## Verification

The previous launcher ignored the profile and attempted to start QEMU
with no isolation choice. The updated launcher rejects that case before
launch. A malformed patch stopped generation and left no guest files.

The default QEMU boot and Talos seed tests passed. A second boot used
3 CPUs, 3072 MiB of RAM, a 21 GiB disk and VirtIO GPU PCI. The running
QEMU arguments used the configured first lease. The seed used the same
address and a nondefault API port. A later patch overrode the hostname
as expected. Talos reported NoCloud as its only source, the API became
healthy and the cached image checksum stayed unchanged.

The argument test covers KVM and outbound networking. The real boots
used TCG and isolated networking because the host lacks a KVM device
and the checks require no external connectivity.

Review found that the seed and boot tests still expected the original
profile. The seed test failed with a hostname override and API port 7443.
Both tests passed with the alternate profile after checking public inputs
and the hostname from the merged seed. Reversing the patches changed the
effective hostname. A 1 GiB disk failed before launch and left no files. A
quoted date as the cluster name also passed once the test compared the
decoded Kubernetes cluster name and endpoint.
