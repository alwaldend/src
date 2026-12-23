## ADDED Requirements

### Requirement: Offline Tensor experiment

The probe SHALL request NPU execution for a selected model and distinguish
inference results from proof of TPU execution.

#### Scenario: Model rejected

- **WHEN** initialization or decode fails
- **THEN** the probe reports the failed stage without retrying on CPU
