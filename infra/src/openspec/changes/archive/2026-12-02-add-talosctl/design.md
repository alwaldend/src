## Decision

Use the existing binary toolchain rules to download the publisher's Linux
x86-64 and ARM64 executables. Keep the version and checksums in the third-party
lock and use a Bazel alias under `tools/`.

## Acceptance

`bazel run //tools/talosctl -- version --client` reported v1.14.7 on Linux
x86-64. Both platform downloads matched the publisher's checksums.
