---
title: OCI layers
description: Package files for OCI images with Bazel.
---

Use `oci_layer` for tar archives passed to `oci_image` through `tars`.

```starlark
load("//tools/oci:defs.bzl", "oci_layer")

oci_layer(
    name = "app_layer",
    srcs = [":app"],
    package_dir = "usr/local/bin",
)
```

By default, the registered Zstandard toolchain produces a `.tar.zst`
archive with a long match window for repeated data in large libraries.
Set `compression = "gzip"` for `.tar.gz` or `compression = "none"` for
plain `.tar`. The macro sets the extension and compressor and forwards
file selection, layout, and permissions to `pkg_tar`.

Run `bazel test //tools/oci:layer_test` to verify all three formats.
