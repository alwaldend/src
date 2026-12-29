## Context

The image serves personal and evaluation rentals. Both pass the selected profile to the worker and deliver TLS separately over SSH.

## Goals / Non-Goals

Keep one worker, the existing ComfyUI release and model selection. Avoid upstream image layers and runtime package installation. GPU execution requires a separately authorized rental.

## Decisions

Follow the Llama worker by starting with the repository Ubuntu base and adding only the runtime files. Pin ComfyUI source and the compatible Linux Python wheels directly. Ship PyTorch’s CUDA libraries once. Load the repository workflow catalog in place of upstream template media. Use Vast entrypoint mode and the same account-key OpenSSH launcher as Llama. The provider receives only a validated profile name and port mappings. Send any gated-model token alongside the private TLS bundle over verified SSH.

## Risks / Trade-offs

CUDA libraries remain large. Test imports and CPU startup on the packaged filesystem in addition to the profile and proxy tests. Check all layers for unwanted payloads, since deleting files later cannot reduce downloaded bytes.

## Verification

The previous worker failed the layer check on JupyterLab. The new image
starts on the shared Ubuntu base, passes the layer check and loads the
frontend and 690 native nodes without network access. The smoke test
turns off proxy forwarding so the HTTP check stays on loopback. Both
worker images accepted public-key SSH on loopback. A separate CPU check
loaded the two sets of profile nodes and found every required class.
The offline tests covered all 18 profiles, the launch request, missing
gated credentials and private delivery. GPU inference remains untested.

Docker Hub accepted `alwaldend/infra_image_gen:0.44.0-2` at
`sha256:603aefa498127973e34ea9712c55397fd7325270622595e10fd60676db312b28`.
The 13 layers total 5,091,747,282 bytes in the registry. The publisher
verified the tag and an anonymous read matched the manifest and configuration.
The previous upload was stopped before the old tag existed.
