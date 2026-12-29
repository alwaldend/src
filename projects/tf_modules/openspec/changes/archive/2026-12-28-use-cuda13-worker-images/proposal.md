## Why

The CUDA 13 image needs compatible drivers before startup.

## What Changes

- Raise the default CUDA capability in the shared offer declaration used by Terraform and the evaluator.

## Capabilities

### Modified Capabilities

- `vastai-offer-order` — Select CUDA 13 hosts by default.

## Impact

Keep the compatibility floor in the existing filter declaration so Terraform and evaluation callers agree. Older hosts become ineligible for new searches.
