## Context

Even with the AL helpers cached, Terraform commands resolve Go and LLVM for one more launcher.

## Decisions

Bind the runner in the repository AL package. Use the existing toolchain selection and aggregate refresh. Leave standalone rules and test maps source-backed.

## Risks / Trade-offs

Cached tools can become stale. Verify refresh, independent fallback, source-only configurations and offline startup.

## Verification

An isolated cache gained the eighth executable. Refresh replaced a stale
runner and an individual install restored a missing runner. Configured queries
for the shared Terraform commands showed no Go or LLVM toolchains with a
warm cache. The test maps, CI, release and ARM configurations used source.
A fresh output directory built the shared commands with repository downloads
disabled. The offline version fixture verified arguments, injection and input
files with both the cached and fallback runners. No Terraform plans ran.
