## Why

One active session can use more GPU memory for Qwen4 weights while keeping
the full 262144-token context on a 48 GB rental.

## What Changes

- Offer a single-slot AtomicChat Q8_0 profile with the existing vision projector and repair adapter.
- Keep the two-slot Q5 default and direct repository selections compatible.

## Capabilities

### Modified Capabilities

- `llama-model-selection` gains a named single-session Qwen4 choice.

## Impact

The rental configuration, Terraform selection, tests and operator instructions
change. Selecting a different profile replaces an existing rental.
