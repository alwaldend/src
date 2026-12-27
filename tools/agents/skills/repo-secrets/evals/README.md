---
title: Repository secrets evaluations
---

# Repository secrets evaluations

The cases cover injection, accidental exposure, explicit authorization and
interactive input with automatic export enabled. The offline Bazel target
validates the Promptfoo configuration, cases and staged skill without making
a model call. The [Vault command fixture](../../repo-infra/evals/vault_input_test.sh)
exercises the component example with a fake consumer and dummy input.

A live target is omitted because representative behavior requires access to
repository-specific `BUILD.bazel` wiring, Vault authentication and policy state,
and possibly sensitive Terraform or deployment tooling. Supplying those tools
or credentials to a model evaluation would be unsafe and non-reproducible.
Offline validation does not demonstrate correct secret handling; it only proves
that the public, placeholder-only evaluation assets load.
