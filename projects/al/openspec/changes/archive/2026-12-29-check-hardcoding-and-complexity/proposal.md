## Why

A passing default configuration can hide a hardcoded setting or a second
implementation of an operation the project already supports.

## What Changes

- Make hardcoding and complexity explicit checks in delivery reviews.
- Exercise both checks in a case that also requires preserving a fixed protocol value.

## Capabilities

### Modified Capabilities

- `review-delivery` covers the checks and their outcomes in local review evidence.

## Impact

The AL delivery skill and its evaluations change. The CLI stays unchanged.
