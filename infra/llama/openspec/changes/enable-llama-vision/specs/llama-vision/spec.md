## ADDED Requirements

### Requirement: Default model image input

The Vast llama.cpp deployment SHALL enable image input for the configured AtomicChat Qwen4 model with a checksum-verified projector.

#### Scenario: Configure the default model

- **WHEN** the Ansible playbook configures a rental serving the matching model
- **THEN** llama.cpp reports vision support and accepts an image in a chat completion

#### Scenario: Runtime configuration fails

- **WHEN** the model fails to report vision support after new launch arguments are applied
- **THEN** the playbook restores the previous launch arguments and reports the failure
