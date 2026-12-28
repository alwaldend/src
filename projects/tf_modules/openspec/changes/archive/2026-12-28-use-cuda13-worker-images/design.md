## Context

The CUDA 13 image needs compatible drivers before startup.

## Goals / Non-Goals

Select CUDA 13 hosts by default. Leave active rentals alone.

## Decisions

Keep the compatibility floor in the existing filter declaration so Terraform and evaluation callers agree. Older hosts become ineligible for new searches.

## Risks / Trade-offs

The new worker requires a CUDA 13 host and a container engine that accepts Zstandard layers. Exercise a mocked offer search and check the shared evaluator and rental consumers.

## Verification

The loopback Terraform search failed with the earlier CUDA 12.9 filter and passed with the default of 13.0. Evaluation, Terraform rental and module checks passed. A marketplace comparison on 2026-12-28 retained all eligible offers across the three ComfyUI hardware profiles.
