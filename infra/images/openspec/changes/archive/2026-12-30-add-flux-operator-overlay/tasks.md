## 1. Update the Flux mirror inventory

- [x] 1.1 Resolve and verify all eight Flux 2.10.2 image indexes.
- [x] 1.2 Build the isolated Flux publication target and test the operator overlay against its separate image inventory.

## Verification

The seven controller indexes matched the upstream Alpine metadata bundled with the operator. Fetching the CLI and all seven controllers by digest returned the same bytes as fetching by release tag. Each index covers Linux AMD64, ARM and ARM64. The publisher built. The overlay test failed with the upstream image and passed after the Forgejo override.
