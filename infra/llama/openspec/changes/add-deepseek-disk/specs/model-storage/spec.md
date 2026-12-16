## ADDED Requirements

### Requirement: Rental disk follows the selected repository

Terraform SHALL request 350 GB for the AtomicChat DeepSeek V4.1 Flash 1214 Uncensored GSQ-RCO GGUF repository and 100 GB otherwise.

#### Scenario: DeepSeek selected

- **WHEN** the operator selects the DeepSeek profile or its repository with or without a quantization
- **THEN** the rental requests 350 GB with a USD 1.05 hourly limit and CPU expert offload

#### Scenario: Other models

- **WHEN** the operator keeps the Qwen4 default or selects an unrelated repository
- **THEN** the rental requests 100 GB with the shared hourly limit

### Requirement: Tune the existing DeepSeek rental

Ansible SHALL limit CPU worker threads and configure GPU expert caching on the selected DeepSeek rental.

#### Scenario: Preserve context during tuning

- **WHEN** tuning the DeepSeek model on the 48 GB GPU
- **THEN** the model serves one 262144-token slot without replacing the rental

#### Scenario: Compact a long conversation

- **WHEN** a client switches prompts during context compaction
- **THEN** DeepSeek runs without the host prompt cache and retains its 28 GiB GPU expert cache

#### Scenario: Faster default answers

- **WHEN** a client sends a default DeepSeek chat request
- **THEN** the server starts with direct answers and accepts an explicit request to think
