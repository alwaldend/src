## Context

CPU, memory and SSD quotas vary by zone. The original size was fixed.

## Goals / Non-Goals

Allow explicit sizing within the existing preemptible platform. Leave
access, teardown and quota management unchanged.

## Decisions

Pass a typed Terraform object for the three sizes. A complete override
makes the CPU and RAM combination explicit. Leave platform availability
and valid combinations to Yandex to avoid maintaining a local copy of its
catalog. Keep the existing zone input.

## Risks / Trade-offs

Omitting previous overrides on a later apply can replace resources.
Review the plan and use identical inputs for the duration of a rental.
