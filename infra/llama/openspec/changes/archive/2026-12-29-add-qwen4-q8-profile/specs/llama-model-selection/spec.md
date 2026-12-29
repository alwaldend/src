## ADDED Requirements

### Requirement: Single-session Qwen4 profile

The rental SHALL offer `atomicchat-qwen4-q8` with Q8_0 weights and one
slot. Both AtomicChat Qwen4 profiles SHALL use the same verified F16
projector and repair adapter.

#### Scenario: Choose one session

- **WHEN** the operator selects `atomicchat-qwen4-q8`
- **THEN** the server loads AtomicChat Qwen4 35B A3B Uncensored Q8_0 with
  one slot of the requested size, defaulting to 262144 tokens

#### Scenario: Retain concurrent sessions

- **WHEN** the operator omits the model selection
- **THEN** the server retains AD-Q5_K_M with two slots of 262144 tokens each by default
