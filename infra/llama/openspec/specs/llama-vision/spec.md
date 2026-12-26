# llama-vision Specification

## Purpose

The llama.cpp rental uses a checksum-verified projector to accept image input
for the configured AtomicChat Qwen4 model.

## Requirements

### Requirement: Default model image input

The Vast llama.cpp deployment SHALL enable image input for the configured
AtomicChat Qwen4 model with a checksum-verified projector.

#### Scenario: Configure the default model

- **WHEN** the worker starts a rental serving the matching model
- **THEN** llama.cpp loads its verified projector and accepts an image in a chat completion

#### Scenario: Projector verification fails

- **WHEN** the worker cannot obtain a projector matching the configured digest
- **THEN** startup fails before llama.cpp loads an unverified projector

#### Scenario: No projector configured

- **WHEN** the operator selects a repository without a projector
- **THEN** the worker passes `--no-mmproj` to disable automatic projector loading
