---
title: Repository infrastructure evaluations
---

# Repository infrastructure evaluations

`vault_input_test` runs the documented Bash example with a fake consumer and
dummy input. It checks the input bytes, inherited environment and consumer
status. Empty lines, immediate EOF and partial lines ending at EOF must
stop before the consumer runs.

The offline cases cover stage ownership, Terraform and Ansible package helpers,
local-only and mixed DNS records under the same credential settings, and
the difference between offline validation and a live plan that can create
backend records. Other cases cover Yandex Cloud service accounts, AppRole
bootstrap, KV capabilities, authorized credential writes and token metadata.
They also cover Ansible variable precedence and
launcher listeners, host package ownership, and Host/priority/certificate
behavior across chained Traefik proxies, DNS operational prerequisites, and
runtime DNS discovery, non-apex ownership across types and views, and
independent verification records at the zone apex.

The Flux case checks ownership of the platform sync, target configuration
and separate builds of the hub and cluster-specific overlays. The repo-kustomize
cases cover vendoring and workload secrets.

The temporary image bucket case checks the encryption default and when
a project may document an exception.

Terraform cases cover required XCP-ng VM module adoption, fixed memory for
unverified guests, disk preservation, text-mode inspection without saved plans or JSON,
preferring native provider environment variables over redundant credential
inputs, retaining explicit inputs for distinct aliased identities,
reviewing the plan held by an interactive apply, reporting incompatible
saved-plan-only targets without bypassing them, and reviewing remaining work
after partial failure, including when a necessary prerequisite apply leaves
a full plan still to be completed. Normal text in agent transcripts is intentional;
durable evidence contains only sanitized summaries.
Migration cases cover cleanup of completed `import`, `moved`, and `removed`
blocks and migration-only files and helpers, authorized removal of a state-only
`terraform_data` entry, and the final no-change plan. Pending transitions stay
available for states that still need them.

Local-tool cases cover creation-only `terraform_data` provisioners without
automatic invalidation, Bazel runfiles, existing AL credentials, Vault caching,
and interrupted creation without blind retries or deletion. Offline evaluation
validation checks this harness; the Forgejo owner's isolated executable and
Terraform fixture supplies behavioral evidence for its implementation.

Its required offline Bazel target validates the Promptfoo configuration,
referenced cases, and staged skill without making a model call.

A live target is omitted because representative behavior requires inspecting a
real component, invoking Bazel wrappers, and reasoning about Vault, provider,
backend, and remote state. The read-only Promptfoo subject has none of that tool
or state surface. Offline validation does not show that a plan is safe, that a
playbook is safe to run, or that a record matches the deployed zone; those
claims require an isolated fixture or authorized plan review.
