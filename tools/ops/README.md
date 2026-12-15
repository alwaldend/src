---
title: Ops
description: Build Nanos unikernel disks with OPS and Bazel
tags:
  - nanovms
  - unikernels
  - ops
---

## Build a guest disk

On Linux amd64, install `qemu-img` and supply a static Linux amd64
executable and a self-contained OPS JSON profile.

```starlark
load("//tools/ops:defs.bzl", "ops_image")

ops_image(
    name = "guest",
    binary = ":server",
    config = "ops.json",
)
```

`bazel build :guest` produces `guest.qcow2` and `guest.qcow2.sha256`.
Set `out` to change the disk filename. The checksum follows that name
and can be verified with `sha256sum --check` from the output directory.

The rule runs the pinned OPS tool with the repository's Nanos release
and common files in a local sandbox with network access blocked.
It sets the temporary raw image name, converts the disk to QCOW2 and
checks it with `qemu-img`. Keep boot tests with the guest that defines
the expected startup behavior.

## Links

- Site: https://ops.city/
- Nanovms site: https://nanovms.com/
