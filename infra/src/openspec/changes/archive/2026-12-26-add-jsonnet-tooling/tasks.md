## 1. Tooling

- [x] 1.1 Add the approved compiler and formatter through existing binary toolchains with publisher-verified integrity.
- [x] 1.2 Add a declared-input, declared-output sandboxed Jsonnet compilation rule and verify actual tool execution.
- [x] 1.3 Regenerate shared metadata, validate the exact candidate and deliver source without installation or deployment.

## Archive review

The compiler and formatter both pin Jsonnet 0.22.0 with integrity. Comfy
workflows consume the tools and 089f3def8 records execution tests.
