## Decision

Use a Bazel alias, following `//tools/kubectl`. The third-party package owns
archive selection, digests, and runtime files.

## Acceptance

Run the alias with `--version` and generate an offline S3 input skeleton.
On Linux x86-64 the alias reported version 2.42.5 and produced the same S3
input skeleton as the third-party target.
