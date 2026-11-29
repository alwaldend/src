---
title: AWS CLI
description: Amazon Web Services command-line interface
---

Run [AWS CLI v2](https://github.com/aws/aws-cli/tree/v2) through Bazel on Linux
x86-64 or ARM64.

```sh
bazel run //third_party/com_amazonaws_aws_cli:aws -- --version
```

Bazel downloads the versioned archive and bundled runtime from AWS. The
[toolchain lock](binary_toolchain.json) records the version and SHA-256 digests.
