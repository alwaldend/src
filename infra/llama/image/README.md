---
title: Llama.cpp worker
description: Ubuntu GPU worker for the Vast.ai llama.cpp rental
---

The [rental](../README.md) runs one Linux AMD64 image for all
model profiles. The image layers the [verified release](../../../third_party/com_github_ggml_org_llama_cpp/README.md)
and its CUDA libraries and UI on the shared Ubuntu base. It contains no GGUF
weights, adapter downloads, TLS private keys or rental credentials.

Vast SSH mode overrides the OCI entrypoint. Terraform reads the same executable
path from `images.json` and runs it through the startup hook. Arguments pass
directly to `llama-server`. The optional `LLAMA_ASSETS` JSON array carries
public download URLs, local paths and SHA-256 digests.

The OCI entrypoint uses `llama download` for the selected projector and adapter.
It verifies each SHA-256 digest before installing or reusing the file.
`llama-server` selects CUDA0, downloads the model with `-hf` and serves the
UI and API on loopback. The entrypoint stops both processes if either exits.

The pinned [Traefik binary](../../../third_party/io_traefik_traefik/README.md)
listens on port 7860. Terraform installs the private routing configuration
over verified SSH. It contains the default IP certificate, key and bcrypt
login. Traefik watches the directory for atomic replacements, authenticates
all routes, removes the client Authorization header and checks the backend's
`/health` endpoint before routing traffic. The rental has no Vault credentials.

Publish `alwaldend/infra_llama` with `:publish` for Forgejo or
`:publish_dockerhub` for Docker Hub after the
repository exists. Both use the same build-derived digest. Run
`bazel test //infra/llama/image:all` for offline checks.

Run `bazel run //infra/llama/image:smoke` with Podman to check the
packaged server, UI, trust bundle and worker refusal to run without CUDA.
The smoke test disables networking and needs no GPU or rental credentials.
