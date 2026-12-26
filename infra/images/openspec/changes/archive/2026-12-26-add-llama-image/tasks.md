## 1. Runtime

- [x] 1.1 Package the existing server and UI on the pinned base.
- [x] 1.2 Verify the launch contract and publication inventory offline.

## Rental TLS

- [x] Load the SSH-delivered TLS bundle and support rotation without restarting inference.
- [x] Delegate HTTPS to Traefik and downloads to llama.cpp.
- [x] Use the same executable for the OCI entrypoint and Vast SSH startup.
- [x] Publish the llama.cpp image as `alwaldend/infra_llama` on both registries.

## Archive review

The llama launcher validates companion files and supervises both processes.
Smoke tests check CUDA refusal and the README covers both publishers and
verified SSH.
