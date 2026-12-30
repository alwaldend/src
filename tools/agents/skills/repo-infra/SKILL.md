---
name: repo-infra
description: >-
  Implement, review or diagnose infra/**, host_bot, Terraform, Ansible, DNS,
  Flux registration, infrastructure AL configuration and Vault operations.
  Use for deployment diagnostics, including SSH, Yandex Cloud CLI and Vast.ai workers.
---

# Work with repository infrastructure

Start with the applicable `AGENTS.md` and the component README. Treat source
as desired state. Live changes require explicit authorization for the exact
operation and scope through the owning declarative workflow. Use `al-openspec`
for every repository change and `project-layout` for new paths.

## Select the owning stage

Follow `repo-kustomize` for new Kubernetes deployments, Bazel vendoring
and Vault-backed ExternalSecrets. Use [Flux registration](references/flux.md)
for remote targets. Helm is deprecated. Use `repo-helm` to maintain existing
releases and migrate them only when requested.

Start at `infra/<component>/` or the personal host under `users/<user>/<host>/`.
Use only the stages the component needs. Read the linked procedure for the
task and check the owning BUILD declarations and closest comparable component
before editing.

| Path               | Responsibility                                                       | Procedure                                                                                                     |
| ------------------ | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `approle/`         | Component Vault AppRole and policies, with dedicated Terraform state | [AppRole bootstrap and shared memberships](references/vault.md#separate-approle-bootstrap-from-kv-permission) |
| `tf_setup/`        | Hosts, resource sets and bootstrap objects                           | [Terraform provisioning](references/terraform.md)                                                             |
| `ansible/`         | Host packages, files, services and ingress                           | [Ansible](references/ansible.md)                                                                              |
| `tf/`              | API-side service configuration                                       | [Terraform](references/terraform.md) and `repo-helm` for existing Helm releases                               |
| `infra/flux/sync/` | Reserved for platform sync and remote deployment targets             | [Flux registration](references/flux.md)                                                                       |
| `dns/`             | Record declarations and independent DNS state                        | [DNS packaging and migration](references/dns.md)                                                              |
| `BUILD.bazel`      | AL configuration, authentication and backend selection across stages | [Shared AL flow](references/flow.md)                                                                          |

Keep environment values with the component. Reuse shared behavior in
`projects/tf_modules/` and `projects/ansible_collection/roles/`. For a new
[top-level infrastructure project](../../../../infra/README.md), include the
creation `date` (`YYYY-MM-DD`) and a concise `description` in README front
matter. Preserve the date on routine edits. Recover a missing date from the
first tracked revision across renames. Verify the rendered Infra index.

## Choose a check or operation

Use `al-bazel` to run existing targets and select checks. Add `repo-bazel`
when changing the build graph. Confirm generated names with a scoped
`bazel query` when needed.

- **Offline validation.** Start with `git diff --check`. Use the stage's
  [Terraform checks](references/terraform.md#validate-without-mutation),
  [Ansible syntax tests](references/ansible.md#validate-without-deploying)
  or [DNS lint and tests](references/dns.md#declare-and-package-records).
  Include `bazel test //:buildifier_test` for BUILD and Starlark edits.
- **Live Terraform.** [Review the owning plan or interactive apply](references/terraform.md#review-and-apply-interactively)
  only within the requested scope. Even a plan can initialize Vault records
  and acquire a lock. Never use a plan or playbook run for offline validation.
- **Credentials.** Apply `repo-secrets` to all secret-bearing work. For
  [Vault operations](references/vault.md) or [SSH keys](references/ssh.md),
  establish the identity and scope first.
- **Remote inspection.** Follow [read-only diagnostics](references/diagnostics.md)
  with the project's SSH identity. Never substitute fleet maintenance access.
  For custom GPU workers, see [Vast.ai rental access](references/vastai.md).

## Yandex Cloud CLI

Use the [component service account runner](references/yc.md) for read-only
folder diagnostics with the pinned CLI.

## Review resource limits and encryption

Set supported caps, including bucket size and maximum worker count. Use the
requested limit or the workload's expected peak and check provider units.
Billing alerts alone cannot cap usage. Flag missing limits during review.

Encrypt every bucket at rest, including temporary and private buckets.
Verify that writers can encrypt and readers can decrypt objects.
Document any exception to a cap or encryption alongside the resource with
its specific operational reason.
