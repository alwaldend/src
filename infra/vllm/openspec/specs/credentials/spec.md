# credentials Specification

## Purpose

The vLLM project obtains its own Vast.ai team key through its Vault AppRole's
membership in the rental group.

## Requirements

### Requirement: Dedicated rental credentials

The vLLM project SHALL use its own Vault AppRole and receive a dedicated team key through Vast.ai rental group membership.

#### Scenario: Issue a key for vLLM

- **WHEN** the team root reconciles a rental group containing `src_infra_vllm`
- **THEN** it delivers the vLLM key to `secrets/alwaldend.com/vault1/approles/src_infra_vllm/vastai`
