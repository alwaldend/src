## Context

The APT lock is shared. Each Bazel image chooses a subset.

## Goals / Non-Goals

Supply CPython 3.12 and its runtime libraries without modifying the Ubuntu base.

## Decisions

Resolve packages through the existing Ubuntu lock target. Check the resulting interpreter by running the worker offline.

## Risks / Trade-offs

The lock uses an explicit library list. Check native imports on the extracted filesystem.
