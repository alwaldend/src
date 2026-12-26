## 1. Upgrade and validate

- [x] 1.1 Verify the Bazel 10 release and exercise shutdown cleanup.
- [x] 1.2 Update the pin and reconcile module resolution.
- [x] 1.3 Validate the lockfile and representative repository targets.
- [x] 1.4 Verify the project idle timeout and output removal on shutdown.

## 2. Restore website dependencies on Bazel 10

- [x] 2.1 Reproduce the website and compile command analysis failures on the pinned release.
- [x] 2.2 Load public rules from the pinned Python and C++ modules in the affected dependencies.
- [x] 2.3 Permit the affected documentation and code generation workflows with transitive checks enabled.
- [x] 2.4 Build both website variants and verify the generated content and tool boundaries.

## Archive review

The repository pins Bazel 10.0.0rc4 and configures a 14400-second idle timeout
with output base deletion on shutdown. The design records isolated probes.
