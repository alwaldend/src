## Decision

Package the official versioned Linux ZIP archives. The launcher and bundled
runtime files share the distribution directory, which the toolchain supplies
in its runfiles. Bazel selects the archive for the execution platform.

## Acceptance

Verify both archive signatures before deriving the SHA-256 pins. On the host
architecture, check the pinned version and generate an AWS CLI input skeleton
to exercise the bundled service model without an AWS API call.

Both archives verified against the [AWS CLI Team signing key][aws-install].
On Linux x86-64, Bazel reported AWS CLI 2.42.5 and generated the same
`s3api list-buckets` input skeleton as the verified upstream executable.

[aws-install]: https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html
