---
name: repo-infra
description: >-
  Implement, review, and validate this repository's infrastructure: Terraform
  stages, Bazel-packaged Ansible, DNS declarations, Vault-backed injection, and
  read-only deployment diagnostics including Yandex Cloud CLI (yc) with AL.
  Use for infra/** and host_bot work,
  BUILD.bazel configuration, tf_setup/tf/ansible packages, dnsconfig.json records,
  or repository Vault targets. Do not use it to authorize live deployment.
---

# Work with repository infrastructure

Infrastructure spans several mechanisms that share one packaging and injection
flow. Read [references/flow.md](references/flow.md) first, then the reference
for the mechanism you are changing. Never treat this skill as authority for a
live operation: mutating infrastructure requires the user's explicit request
for that exact operation and scope.

## Start from ownership and authority

1. Read the nearest `AGENTS.md`, the owning `README.md`, `BUILD.bazel`, and the closest sibling component.
2. Identify which stage owns the change: `tf_setup` (provisioning/bootstrap),
   `tf` (service or API configuration), `ansible/` (host deployment), or
   a component-owned `dns/` Terraform root (records). Prefer a separate DNS
   root with its own state and DNS-only credentials, independent of VM
   provisioning. Keep canonical declarations in the component's
   `dnsconfig.json`. Reusable behavior belongs in `projects/tf_modules` or
   `projects/ansible_collection/roles`.
3. Inspect the real generated targets with `bazel query`; label
   maps vary by package and are the source of truth. Follow `al-bazel` and
   `repo-bazel` for every invocation.
4. Load `repo-secrets` for secret-valued work and `al-openspec` when the change
   needs durable requirements or continuation state.

## Record project metadata

When adding a top-level infrastructure project, follow the
[Infra README](../../../../infra/README.md) and require both `date` and
`description` in the project's README front matter. Set `date` to the creation
date in `YYYY-MM-DD` format and preserve it during routine edits. Recover a
missing date for an existing project from its first tracked README revision,
following renames. Write a concise description of what the project does.
Verify the project's position and description in the rendered Infra index.

## Cap resource usage by default

Set explicit caps wherever the resource supports them, including bucket
size limits and maximum worker counts. Use the requested limit or size it
for the workload's expected peak and verify the provider's units. Billing
alerts alone do not limit usage.

During review, flag missing caps unless there is a concrete operational
reason to leave the resource uncapped. Document that reason alongside
the resource definition.

## Encrypt buckets by default

Enable encryption at rest by default for every object storage bucket,
including private and temporary buckets. Verify that writers can encrypt
and readers can decrypt objects. If a bucket must remain unencrypted,
document the specific reason alongside its infrastructure definition.

## Keep the shared flow intact

Terraform packages declare `.tf` files and module inputs in `data`, select
provider labels through `providers`, pass one or more `al_config` labels, and
expose commands with `al_terraform_binary_map` from
`//tools/al:al_terraform.bzl`, passing `configs` and `plugin_labels` directly. Follow the
[Terraform rule owner](../../../../tools/rules_terraform/README.md) for provider
pinning and installation; do not add source `.terraform.lock.hcl` files.
Ansible packages package runtime files as
`pkg_files`/`pkg_filegroup`, build with `al_ansible_binary`, and run through
`al_binary_run`/`al_binary_run_map`. Use `al_inject` with named `res_<type>` maps for injector declarations.
Authentication, state backend, and secret values arrive through small authentication, plugin and plugin-call targets
composed with `al_config` and selected by labels (`tf=setup`, `tf=main`,
`ansible=1`). Component auth explicitly extends `//tools/al:auth`; aggregate
reference order does not select overrides. Keep short declarations inline.
Use local `defs.bzl` only for significant reuse or a substantial readability gain
from complex graphs, long templates or construction logic; call common target
macros directly. Use `vault_tf_backend` for each backend call. Plugin executable runfiles
propagate through configuration dependencies; wrappers select labels with
`plugin_labels` dictionaries. Never replace that flow with
committed credentials, a host `vault`/`terraform` binary, or an unprefixed
ad-hoc command.

`al_plugin(plugin = "tf_backend", ...)` is the repository's Vault-backed
HTTP state backend: the plugin stores lock and state as Vault KV entries under
the AppRole's own path and creates them on first use. It is not an object-storage
bucket, and switching to `backend "s3"` or adding a `tf_backend` module bucket
is not required for a new component.

Do not commit `.terraform/`, state, plans, environment files, or credentials.

## Yandex Cloud CLI

Use `bazel run //tools/yc -- version` for a credential-free check. For
read-only diagnostics, find the owning component's `infra_yc_auth` and
`al_config` in its BUILD file. Confirm the AppRole, folder and IAM key
reference match the request. Use the existing component runner if present.

When adding a runner, keep the existing Terraform labels and add a dedicated
`"yc": "main"` label only to the intended `infra_yc_auth` call. Keep that
injector in the component's `:al` configuration. Select it with
`al_binary_run` from `//projects/al:defs.bzl` so backend and bucket
credentials stay out of the command.

```starlark
al_binary_run(
    name = "yc",
    args = [
        "$(rootpath //tools/yc:service_account)",
        "$(rootpath //tools/yc)",
    ],
    configs = [":al"],
    data = ["//tools/yc", "//tools/yc:service_account"],
    plugin_labels = {"yc": "main"},
)
```

AL supplies `YC_SERVICE_ACCOUNT_KEY_FILE`, `YC_CLOUD_ID` and `YC_FOLDER_ID`.
The CLI needs a [service account profile](https://yandex.cloud/en/docs/cli/operations/authentication/service-account).
The helper imports the temporary key into a private home, sets both IDs
and removes the profile on exit. Never print keys, tokens or configuration
dumps, use a personal profile as a fallback, or run `yc init` on the host.

Replace the example package with the owner. Check the selected folder before
querying resources within the account's permissions.

```sh
bazel run //infra/example:yc -- config get folder-id
bazel run //infra/example:yc -- compute instance list --format json
```

Limit output to the fields needed for diagnosis. Make infrastructure changes
through the authorized declarative workflow.

## Terraform

For Helm charts and `helm_release` integration, follow `repo-helm`.

For XCP-ng VMs in Terraform, use the shared
[`xenorchestra_vm` module](../../../../projects/tf_modules/xenorchestra_vm/README.md).
Do not declare raw `xenorchestra_vm` resources in infrastructure roots.
Check guest balloon support and the workload's safe minimum before enabling
dynamic memory. Use fixed RAM if either is unknown.

Prefer the pinned provider's documented environment variables for credentials
and endpoints, supplied through the existing injection flow and shared helpers.
Avoid redundant Terraform variables and provider arguments when those native
variables suffice. Keep explicit provider inputs when the provider lacks
environment support or aliases need different identities in the same process.

Prefer native provider operations. When Terraform needs a packaged tool,
route the invocation through an operation-specific module in
`projects/tf_modules`.

Read [references/terraform.md](references/terraform.md) for the stage choice,
module conventions, text-mode interactive review, format/plan targets, and
the required cleanup after one-time state migrations. It also covers
first-boot VM configuration and creation-only bootstrap through packaged
local tools. Apply the root `AGENTS.md` plan-artifact policy. Treat
`tf.apply`, `destroy`, `import`, and state operations as mutating.

## Ansible

Read [references/ansible.md](references/ansible.md) for the packaged execution
model, idempotency, handler, and injection rules. Never run a playbook target
as a syntax check; it can mutate inventory hosts.

## DNS

Read [references/dns.md](references/dns.md) before adding or changing records.
Record definitions remain in each owner's `dnsconfig.json`; Terraform modules
consume them. The DNS linter discovers those files at runtime, prints their
declarations as a table, and enforces one source file per domain name.

## Vault operations

For component-local AppRole placement and bootstrap, component credentials, KV capabilities,
and token operations, read [references/vault.md](references/vault.md).

## Diagnostics

Use the owning project's SSH target and its own authentication for remote
inspection. For example, use `//infra/ingress:ssh` for ingress gateways.
If the target is missing, follow the diagnostics procedure before adding one.
Do not substitute the fleet maintenance identity.

Read [references/diagnostics.md](references/diagnostics.md) for the read-only
audit procedure and the evidence a finding must carry.

## SSH keys

Read [references/ssh.md](references/ssh.md) to identify Vault entity public
keys, retrieve Forgejo's public signing key, choose authentication or signing
scope, and publish a public key to Vault with read-only consumer access.

## Validate without mutating

| Change         | Non-mutating check                                                                     |
| -------------- | -------------------------------------------------------------------------------------- |
| Terraform      | `bazel test //path/tf:tf_tests.fmt_test`; an authorized live review can use `:tf.plan` |
| Ansible        | `bazel build //path/ansible:ansible_bin`                                               |
| DNS            | `bazel run //infra/dns:lint`; `bazel test //infra/dns:config_test`                     |
| BUILD/Starlark | `bazel test //:buildifier_test`                                                        |
| Any            | `git diff --check`                                                                     |

Start verification with `git diff --check`, then the narrowest package targets.
A Terraform plan contacts the configured backend and providers; it is a live
review, separate from offline implementation validation. When that access is
unauthorized or unavailable, still run formatting and Bazel build/tests and
report the precise limitation. Summarize plans for additions, changes, destroys, replacements, and
sensitive or security-impacting changes without copying secret values.

## Vast.ai rental access

For custom workers that need a shell, prefer Entrypoint (`args`) mode with
OpenSSH installed at image build time. Start it before model downloads.
Validate the account key from Vast’s `SSH_PUBLIC_KEY` environment variable.
Avoid duplicating it in Terraform. Generate host keys per rental and verify
the host fingerprint independently before sending credentials. Request a
direct port and connect to the public IP and mapped SSH port. Reserve room
for application ports when filtering offers.

Vast's SSH proxy changes routing. It still uses managed SSH startup, which
can require package downloads and overrides the image entrypoint. Use managed
modes when the workload needs them or direct access is unavailable.
