## Decision

Pin the v1.14.7 amd64 NoCloud disk with the Xen guest agent under the existing
Talos dependency package. Convert the downloaded raw disk to VHD for the
deployed XO multipart import endpoint. Use the existing prepared-template
target and its checksum and inventory checks.

Keep the boot disk reusable. Xen Orchestra supplies each VM's machine config
separately through its NoCloud config drive.

The Bazel download matched the pinned SHA-256. With qemu-img 11.1.3, the
converted VHD matched the original disk contents and virtual size.
