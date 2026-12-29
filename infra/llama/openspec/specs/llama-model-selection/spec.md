# llama-model-selection Specification

## Purpose

The llama.cpp rental uses repository-maintained model profiles and supports
operator-supplied public Hugging Face models.

## Requirements

### Requirement: Configured llama.cpp model profiles

The rental SHALL read the default model profile from checked-in deployment
configuration. Each profile SHALL specify a Hugging Face repository and MAY
specify a quantization. Operators SHALL be able to select a profile or supply
a public Hugging Face GGUF identifier through the model input.

#### Scenario: Select the Kujira model profile

- **WHEN** an operator selects `kujira-qwen4` for a rental
- **THEN** the native llama.cpp loader receives the Kujira Qwen4 35B A3B
  CHiPS Abliterated repository and the `UD-Q4_K_M` quantization.

#### Scenario: Use the configured default

- **WHEN** an operator omits the model input
- **THEN** the loader receives the repository and quantization associated with
  the default model profile in the deployment configuration.

#### Scenario: Supply a custom repository

- **WHEN** an operator supplies a public Hugging Face GGUF identifier
- **THEN** the loader receives that identifier.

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
