## Decisions

Compare the public Docker Hub manifest with the Bazel output before retiring the old tag. Verify the deployment without renting a GPU.

## Verification

On 2026-12-29 the ComfyUI AppRole, certificate role and dedicated Vast.ai
team key were deployed. The new role could request certificates from its
own issuer role and had no issuance rights on the previous role.

The Docker Hub publisher verified `alwaldend/infra_comfyui:0.44.0-7`.
An anonymous registry read matched the complete local manifest at
`sha256:4426d52a277392e5fbe5c5f0e6f17171eb123637938e2cf308cfc5799a67f0de`
with all 13 layer descriptors. The previous repository was removed.
This rollout did not provision a GPU or exercise live inference.
