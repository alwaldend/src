## Why

The AtomicChat v6 GGUF needs a separate adapter to enable the publisher's repair LoRA.

## What Changes

Install and verify the adapter during the existing Vast runtime rollout.

## Capabilities

- `llama-repair-lora` enables the matching adapter on the rental.

## Impact

The llama playbook and shared Vast role configure the running service without replacing the rental.
