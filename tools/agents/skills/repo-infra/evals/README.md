---
title: Repository infrastructure evaluations
---

# Repository infrastructure evaluations

This suite describes the contract for routing and executing infrastructure work
through the consolidated skill: choosing the owning stage, grouping cohesive
Terraform resources into modules, preserving the shared packaging and injection
flow, selecting Yandex Cloud service accounts for CLI diagnostics, distinguishing AppRole bootstrap from KV capabilities, preparing
component credential writes with private stdin and exact authorization,
inspecting token metadata without disclosure, and validating
without mutating live systems. It also covers Ansible variable precedence and
launcher listeners, host package ownership, and Host/priority/certificate
behavior across chained Traefik proxies, DNS operational prerequisites, and
runtime DNS discovery, non-apex ownership across types and views, and
independent verification records at the zone apex.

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
