## Why

Repository evals repeated Sol model and reasoning settings across 39 Promptfoo
configurations. A single checked-in configuration lets one change update the
subject and judge model.

## What Changes

Use GPT-6.2 Sol throughout the repository's Codex skill evaluations. Let each
Bazel target select its own cases from its existing fixture and use a profile
in the shared config for genuine differences in execution.

## Impact

Promptfoo configurations and Bazel targets for repository skill evaluations,
including review-agent. The shared-config support lives in rules_promptfoo.
