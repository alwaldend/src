---
title: Llama.cpp worker
description: Ubuntu GPU worker for the Vast.ai llama.cpp rental
---

The [rental](../README.md) runs one Linux AMD64 image for all
model profiles. The image layers the [verified release](../../../third_party/com_github_ggml_org_llama_cpp/README.md)
and its CUDA libraries and UI on the shared Ubuntu base. It contains no GGUF
weights, adapter downloads, TLS private keys or rental credentials.

Terraform selects Vast Entrypoint mode (`args`) and supplies `LLAMA_BOOT`
as base64-encoded JSON. It contains the server argument array and optional
companion download URLs, local paths and SHA-256 digests.
Base64 preserves argument boundaries and provides no secrecy. Keep credentials
out of this input. Without it, local runs pass arguments directly to
`llama-server`.

The worker reads the account key from [Vast.ai’s predefined
`SSH_PUBLIC_KEY` variable](https://docs.vast.ai/guides/instances/docker-environment).
Rental startup fails if the value is missing, malformed, contains key options
or lists multiple keys. The worker starts OpenSSH on port 22 before downloading
model files. It generates an Ed25519 host key on first start and prints the
fingerprint to the instance log. Only the supplied public key grants root
access. Local TCP forwarding is limited to the loopback model server.
No startup package manager or Vast SSH hook is required.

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
The smoke test also logs in over loopback with a temporary key. It disables external networking and needs no GPU or rental credentials.
