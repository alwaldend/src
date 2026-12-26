- [x] Exercise first lookup, reuse, changed and nested policies, missing configuration, and specific versus unrelated Git errors through the context handler.
- [x] Implement the context fields, document them, and verify representative outputs.

All nine component tests passed with `bazel test //projects/mcp_cordis/...`. A live lookup for the plugin returned the component README and OpenSpec configuration. Repeating the lookup with the supplied digest reduced instruction content from 18,644 bytes to zero.

## Archive review

Repository context handles known instruction digests, nearest files and LFS
recovery. Truncation tests include permission failures.
