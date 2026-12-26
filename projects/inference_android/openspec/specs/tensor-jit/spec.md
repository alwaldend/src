# tensor-jit Specification

## Purpose

The Android probe requests NPU inference offline and reports model failures
separately from evidence of TPU execution.

## Requirements

### Requirement: Offline Tensor experiment

The probe SHALL request NPU execution for a selected model and distinguish
inference results from proof of TPU execution.

#### Scenario: Model rejected

- **WHEN** initialization or decode fails
- **THEN** the probe reports the failed stage without retrying on CPU
