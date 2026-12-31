## 1. Make both locks explicit

- [x] 1.1 Reproduce the remote requests using blocked GrapheneOS repositories.
- [x] 1.2 Mark both lock families manual and document the scope.
- [x] 1.3 Verify wildcard selection and explicit checks.

## Verification

Use a local repository with an empty `REPO.bazel` and a failing
`BUILD.bazel` as the override for `grapheneos`, `grapheneos_kernel`,
`grapheneos_lock` and `grapheneos_kernel_lock`. With those overrides,
run `bazel build --nobuild`, `bazel test --nobuild` and `bazel fetch`
on `//projects/graphenebook/...`. Each operation reached the manifest
repositories before the change and succeeded afterward. Explicit lock,
desktop and kernel selections still reached the blocked repositories.

Offline whole-repository analysis encountered unrelated uncached
dependencies. A separate query of the complete rule graph found no
nonmanual path to the four repositories.
