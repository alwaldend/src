## 1. Report CI results

- [x] 1.1 Verify balanced log groups and a summary of successful and failed
      phases with the executable fixture.
- [x] 1.2 Document the Forgejo output and validate the OpenSpec change.
- [x] 1.3 Verify standalone group markers and quieter output through the
      Bazel launcher after observing run 40.
- [x] 1.4 Verify nested diagnostics groups and visible failures in the executable
      CI and action fixtures.
- [x] 1.5 Verify that LLVM sees a single WASI SDK directory and compiles the
      SQLite WASI fixture without the sysroot file-count warning.

## Archive review

Node and Go CI runners group output and summarize phase results. The C++
toolchain consumes a single WASI SDK sysroot.
