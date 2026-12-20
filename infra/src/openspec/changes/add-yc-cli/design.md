## Context

The Terraform provider cannot run interactive CLI commands.

## Goals / Non-Goals

Support local Bazel invocation on Linux x86-64. Leave profiles and host setup alone.

## Decisions

Use the kubectl binary toolchain pattern with a versioned Yandex download.
Verify the executable with a separate Bazel fetch and an offline version check.

## Risks / Trade-offs

The digest comes from the official download. Upgrades require reviewing a new
digest and confirming the reported version.

The CLI ignores the Terraform key file environment variable. Use a disposable
home for its profile and logs. Test with synthetic AL injection. The companion
tools/agents change document-yc-auth owns usage guidance.
