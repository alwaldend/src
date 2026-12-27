# Terraform in this repository

## Choose the stage

Use the [component stage table](../SKILL.md#select-the-owning-stage). A
component that keeps its state in files or a database may have no `tf`
package. Document the reason and omit the empty stage.

Prefer grouping related Terraform resources into modules when they form a
cohesive unit with shared ownership and lifecycle. Keep component-specific
modules with their owning stage, and reuse existing modules before extracting
shared behavior. A module should express a useful boundary, not merely wrap
each resource individually.

## XCP-ng virtual machines

Use [projects/tf_modules/xenorchestra_vm](../../../../../projects/tf_modules/xenorchestra_vm/README.md)
for new and migrated VMs. Extend the module for missing behavior. Keep raw
`xenorchestra_vm` resources out of infrastructure roots. Include
`//projects/tf_modules/xenorchestra_vm` in both runtime and test data. Keep
provider configuration, resource-set selection and guest bootstrap in the root.

Check balloon driver support and peak demand. A guest must tolerate its
minimum even during migration. Set `memory_min_mib` equal to `memory_max_mib`
when support or a safe floor is uncertain. Preserve existing maximums unless
resizing is intended. For adoption, map each address with `moved` blocks,
retain disk order and lifecycle guards, and check the plan for unexpected
replacement or deletion. Follow the migration cleanup procedure below.

## Package conventions

Use [`al_terraform_package`](../../../../../tools/al/README.md) from
`//tools/al:al_terraform.bzl` for standard roots. It declares commands and
checks from shared inputs. Put configuration and module sources in `data`,
provider labels in `providers` and the stage's AL configuration and selectors
in `configs` and `plugin_labels`. Use `test_kwargs` to supply backend-free
inputs for validation. See [Grafana's AppRole](../../../../../infra/grafana/approle/BUILD.bazel).
Retain explicit maps for specialized operations. Use the
[reusable Terraform rules](../../../../../tools/rules_terraform/README.md)
directly for standalone offline checks.
Provider pins belong to
[third_party/terraform](../../../../../third_party/terraform/README.md) and are
shared across roots; source `.terraform.lock.hcl` files are not used.

Reuse `backend "http" {}` with the [Vault HTTP backend](flow.md#vault-http-state-backend).
The plugin supplies endpoint, lock URLs and credentials through `TF_HTTP_*`.
The runner's separate `AL_TF_BACKEND_CONFIG_*` support converts values to
literal backend arguments. Keep `.terraform/`, state, plans, credentials and
environment files out of Git.

## Implement safely

- Keep provider constraints compatible with the shared extension pins. Add or
  upgrade providers through the owning Bazel declaration, following the rule
  documentation; do not acquire providers through a runtime registry fallback.
- Prefer the pinned provider's documented environment variables for endpoints
  and credentials. Use the existing AL helper to supply them and remove
  redundant Terraform variables. Preserve explicit inputs when the provider
  lacks environment support or aliases require distinct identities.
- Mark genuinely secret outputs and variables `sensitive`, while remembering
  this does not remove values from state.
- Avoid unnecessary resource renames. When a rename is unavoidable, add a
  `moved` block or clearly document the state migration; never accept
  destroy-and-create by default.
- Format changed files before validation.

## Choose where provider-generated credentials may be stored

Prefer a native provider resource for credential creation when all readers of
the protected Terraform state already have equivalent or greater access to
the target service. For example, a Vault-backed state restricted to deployment
administrators can hold a project token those administrators can already
issue. Use the provider directly and pass the value to a write-only Vault
argument when available so the Vault resource adds no second state copy.
Keep the value sensitive in CLI output and keep it out of checked-in source.

Check the state access policy and the credential's scope. When the state has
readers outside the credential's trust boundary, use a state-free handoff.
An ephemeral resource is suitable only when its plan and apply lifecycles
match the operation. Keep credential issuance and other changes to managed
resources out of planning and refresh.

## Bootstrap through a packaged local tool

When a VM reads a configuration drive at first boot, put guest settings in
the boot configuration if they can take effect at the next VM replacement.
For example, the [Talos cluster module](../../../../../projects/tf_modules/talos_cluster_xcpng/README.md)
seeds VMs with NoCloud, then submits machine configuration updates through
the Talos API without rebooting. Document when the guest
reads the seed and what an explicitly requested replacement does to its disks.
A guest that already has the desired settings needs no reconciliation hook.

Prefer native resources and data sources from the pinned provider. When the
provider lacks an operation and Terraform must own its lifecycle, reuse or
create an operation-specific module under `projects/tf_modules`. Keep tool
invocations such as `local-exec` and `data "external"` inside the module. Give
the module typed inputs for the operation and expose only the results callers
need. Keep deployment selectors and existing credential injection in the
calling root. Avoid a generic module that accepts arbitrary commands.

Package the executable and its runfiles with the module's Bazel target.
Give the module a default executable path relative to its own source. The
calling Terraform target adds the module to its `data` and supplies operation
inputs. Keep a tool path override for isolated fixtures. For a mutating command, use
`terraform_data` and an explicit `local-exec` interpreter pointing to the
packaged executable. For a read-only command, use the external provider with
an explicit program argument list. For example, the
[Forgejo runner registration module](../../../../../projects/tf_modules/forgejo_runner_registration/README.md)
owns its invocation and creation-only behavior.

Creation-time provisioners run when their resource is created. A stable resource
without `triggers_replace` does not rerun on ordinary plans/applies or after
tool edits. Avoid timestamps, executable hashes, and automatic replacement
triggers for credentials intended to be created once and cached. Adding
`ignore_changes` is unnecessary for this creation-only behavior. Changing a
provisioner does not reconfigure an existing external object; document explicit
reconciliation and replacement behavior.

Keep invocation credentials in the established AL environment and pass only
non-secret target selectors as arguments or resource values. Provisioner stdout
is not a Terraform result attribute. A credential-producing tool can store its
one-time response directly in Vault and reuse that cache on explicit repeats,
keeping it out of Terraform state. Do not add a mutating command to a data
source that Terraform may read during planning or refresh.

The tool owns side-effect safety: failed provisioners may run again, and an API
creation can succeed before response delivery or Vault persistence fails.
Distinguish absent cache entries from access failures and check external
identity before creating when the cache is absent. Use the owning backend lock
to serialize execution and document whether standalone concurrency is supported.
Do not delete or recreate objects merely because a one-time response was lost.
Document that Terraform cannot automatically detect external drift or delete
the external object through this bootstrap resource.

Verify the actual executable and provisioner against isolated dummy services,
including plan, initial apply, repeat apply, tool edits, explicit replacement,
partial failure and credential exclusion from logs/state. This source pattern
does not authorize a live plan, apply or bootstrap. The
[Forgejo implementation](../../../../../tools/forgejo/cmd/runner_registration/README.md)
is a creation-only example; its owner documents service-specific inputs and
recovery.

## Complete one-time migrations

Keep `import`, `moved`, `removed`, and one-time migration resources only while
the affected states need them. Once the authorized migration succeeds in every
affected state, verify the final addresses and expected live resources. Remove
the temporary declarations and any files, helpers, and Bazel inputs used only
by the migration before final handoff. Keep a sanitized receipt in the owning
OpenSpec change.

Format and validate the cleaned source, then run the owning full plan. If it
proposes removing a completed state-only helper such as `terraform_data`,
verify that there is no destroy-time provisioner or live resource change.
Reconcile that entry through the reviewed apply when authorized and re-run
the full plan. The final plan must show no changes.

Do not remove a still-required migration or apply it merely to satisfy cleanup
when live mutation is outside the granted scope. Record the pending migration
and cleanup prerequisite, preserve its safe transition, and report reconciliation
as incomplete. Retaining a compatibility declaration requires an explicit,
maintained requirement.

## Validate without mutation

Inspect the package and generated labels. Check formatting and, where
declared, run the backend-free provider validation test. Confirm the test
configuration uses no live plugins or credentials. Grafana's AppRole
package declares both tests.

```sh
bazel query '//infra/grafana/approle:*'
bazel test //infra/grafana/approle:tf_tests.fmt_test //infra/grafana/approle:tf_tests.validate_test
```

If live review is outside the request or unavailable, complete applicable
offline checks and identify what remains unverified.

## Review and apply interactively

A plan contacts Vault and providers. The [state backend](flow.md#vault-http-state-backend)
can create missing records even on a read, and planning can acquire and
release a lock. Establish that the requested live review covers these effects
before invoking the target. For a strict no-write request, stay offline.

Treat `tf.apply`, `destroy`, imports, and state-changing operations as
mutating. A plan that proposes replacements records their impact; executing
those replacements is a separate operation. Execute mutations only within the
explicitly requested and reviewed scope. Summarize a plan for additions,
changes, destroys, replacements, and sensitive or security-impacting changes
without copying secret values.

Follow the root `AGENTS.md` Terraform output and artifact policy. For inspection,
run the owning `:tf.plan` target without `-out` or `-json`. For an authorized
deployment, run the owning `:tf.apply` target in an interactive terminal. Review
the plan displayed by that invocation and answer `yes` only when it matches the
authorized scope; otherwise answer `no`. A standalone plan is advisory: apply
generates a new plan, so review it again before answering.

Review and apply the full plan for each authorized Terraform root. Investigate
unexpected or broken actions, including drift. Determine whether the checked-in
configuration, state, or live resource needs reconciliation. Fix authorized
issues through the owning workflow and regenerate the full plan.

If the plan includes changes outside the authorized scope, decline it even when all
additions match checked-in configuration. Tell the user which resources are
affected, what would change, and the impact on access or cost. Group similar
actions by project. Ask whether to include or defer each group unless the
user has already decided. Keep unapproved actions pending and report what
was applied, deferred, or blocked and why. Review a fresh interactive plan
before applying the full authorized scope.

A partial apply is allowed when necessary for a prerequisite, staged migration,
or recovery. Explain why the full apply cannot proceed, review the exact
authorized subset interactively, and record what the partial plan leaves out.
Then rerun the full plan and handle the remaining actions explicitly before
reporting the rollout complete.

Keep the normal text output in the agent transcript and retain only sanitized
summaries as durable evidence. Terraform's sensitive markings provide the
existing redaction; an extra filtering layer is not required. Text output is
not a guarantee that unmarked secrets cannot appear.

Inspect the owning command contract before execution. Some scoped targets still
require a saved plan. Report that incompatibility instead of saving or consuming
a plan, bypassing their guard, or switching to a broader target or raw Terraform.
A change to that contract is separate source work, not an execution workaround.

Keep the backend attributes supplied by `TF_HTTP_*` unset in source and backend
arguments. The plugin creates a fresh loopback endpoint and credentials for
each invocation. Preserve the owning `:tf.plan` and `:tf.apply` targets so each
establishes its own environment. See the
[HTTP backend configuration](https://developer.hashicorp.com/terraform/language/backend/http#configuration-variables).

Finish formatting and all input-file edits before starting apply. Keep inputs
unchanged while reviewing its prompt; if they change, cancel and start a new
interactive apply. A failed apply can still have completed independent resources
or advanced state metadata without changing resources. Account for those
changes and review the next interactive apply's plan for the remaining work
within the existing authorization before retrying.

When using `bazel run --script_path` launchers, regenerate every
owning launcher used, including both plan and apply, after changing declared
data files. `bazel build` can refresh the manifest while an existing
runfiles directory still omits added inputs or retains dangling links to deleted
ones. Verify each launcher's inputs before planning or applying.

## Diagnose provider startup failures

When provider schema loading fails before a plan, inspect the underlying
plugin startup diagnostic. A Unix-socket bind error can result from a long
`TMPDIR`: the plugin adds its own filename beneath that directory. If the
measured resulting path exceeds the platform's socket-path limit, shorten
`TMPDIR` within the same ignored task scratch and retain room for that suffix.
Re-run the owning target only after this causal change. A schema-loading error
alone does not justify changing provider versions or disabling validation.
