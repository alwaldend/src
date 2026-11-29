## Why

Provide the requested AWS CLI as a pinned, repository-local Bazel tool.

## What Changes

Add AWS CLI v2 for Linux x86-64 and ARM64 using the existing binary toolchain
rules. Verify the publisher signatures and run the CLI through Bazel.

## Capabilities

This package uses the existing repository toolchain contract.

## Impact

The package under `third_party/com_amazonaws_aws_cli` owns the archive pins
and exposes a runnable `aws` alias.
