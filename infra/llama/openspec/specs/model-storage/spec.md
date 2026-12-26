# model-storage Specification

## Purpose

The llama rental sizes its disk for the selected model repository and tunes
CPU threads and GPU expert caching for DeepSeek.

## Requirements

### Requirement: Rental disk follows the selected repository

Terraform SHALL request 350 GB for the AtomicChat DeepSeek V4.1 Flash 1214 Uncensored GSQ-RCO GGUF repository and 100 GB otherwise.

#### Scenario: DeepSeek selected

- **WHEN** the operator selects the DeepSeek profile or its repository with or without a quantization
- **THEN** the rental requests 350 GB with a USD 1.05 hourly limit and CPU expert offload

#### Scenario: Other models

- **WHEN** the operator keeps the Qwen4 default or selects an unrelated repository
- **THEN** the rental requests 100 GB with the shared hourly limit

### Requirement: Tune the DeepSeek rental

Terraform SHALL configure the DeepSeek worker with 12 CPU threads, a 28 GiB
GPU expert cache and one slot with a default context of 262144 tokens.

#### Scenario: Select DeepSeek by repository

- **WHEN** the operator uses the DeepSeek repository directly with a different quantization
- **THEN** the worker retains the profile's CPU expert offload, cache and single-slot configuration

#### Scenario: Compact a long conversation

- **WHEN** a client switches prompts during context compaction
- **THEN** DeepSeek runs without the host prompt cache and retains its 28 GiB GPU expert cache

#### Scenario: Faster default answers

- **WHEN** the worker starts with the DeepSeek profile
- **THEN** llama.cpp uses direct answers by default with reasoning disabled
