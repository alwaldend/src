## Why

The repository configures a search path for a manually installed Yandex Cloud
CLI. A fresh checkout cannot run it through Bazel.

## What Changes

Provide the official Linux x86-64 executable through a checksum-pinned binary
toolchain and document how to run its offline version command.

## Capabilities

The existing repository dependency contract covers this addition.

## Impact

Expose the pinned binary and an AL service account helper under tools/yc. No host install,
cloud authentication or infrastructure operation is required.
