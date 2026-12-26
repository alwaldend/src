# evaluation-offer-order Specification

## Purpose

Use the same offer order as personal ComfyUI rentals and keep it when reserving eligible capacity.

## Requirements

### Requirement: Evaluation offer priority

The evaluation command SHALL default to `short`, use the shared order for `TF_VAR_rental_mode` and reject unknown selections before allocation.

#### Scenario: Competing prices

- **WHEN** the first eligible offer has a cheaper download and a higher hourly price in short mode
- **THEN** the evaluator reserves it before the cheaper hourly offer

#### Scenario: Long session

- **WHEN** long-running mode is selected
- **THEN** the evaluator requests hourly priority and reserves the first eligible result
