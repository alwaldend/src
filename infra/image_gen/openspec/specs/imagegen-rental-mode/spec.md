# imagegen-rental-mode Specification

## Purpose

Select the offer priority with `TF_VAR_rental_mode` for personal rentals and evaluation runs.

## Requirements

### Requirement: Rental mode selection

The image generation deployment SHALL default to `short` and accept `long-running` through `TF_VAR_rental_mode` without changing the hardware profile.

#### Scenario: Default invocation

- **WHEN** the variable is absent
- **THEN** new rentals prefer the lowest download price per GB

#### Scenario: Long session

- **WHEN** the variable is `long-running`
- **THEN** new rentals prefer the lowest hourly price including requested disk
