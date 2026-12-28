## Decisions

Use component-owned manifests and the repository’s pinned uv toolchain. Resolve the two dependency sets independently because their NumPy versions differ. Let Bazel select wheels for the worker interpreter. Keep node archives independent of Python resolution.
