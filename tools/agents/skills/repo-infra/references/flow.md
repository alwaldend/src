# Shared AL configuration

Use the [component stage table](../SKILL.md#select-the-owning-stage) to
locate the relevant package. Trace a command from its wrapper to the
selected configuration, component identity and backend.

## Authentication and injection

Follow the [AL configuration owner](../../../../../tools/al/README.md) for
target composition. Use `repo-secrets` for credential handling and injector
declarations. The [AppRole procedure](vault.md) distinguishes the bootstrap
identity, component token and shared memberships.

1. Check the wrapper's `configs` and `plugin_labels` against its stage.
   For example, `tf=setup` and `tf=main` can select different backends. A
   provider login such as `xo_login` should run only where needed.
2. Trace the selected calls through `al_config`. Configuration dependencies
   supply plugin executables and runfiles transitively. Avoid repeating
   those binaries in the wrapper's `data`.
3. Check that the component AppRole grants only the required access. Keep
   credentials in Vault and use the owning Bazel runner. A host CLI would
   bypass the wrapper's identity and selectors.

## Vault HTTP state backend

Use [`vault_tf_backend`](../../../../../tools/vault/tf_backend/README.md)
with a distinct path and matching labels for each Terraform state. The AL
plugin stores state and lock records in Vault KV under the selected role's
path. This needs no object storage bucket. Even an HTTP GET can initialize
missing records with create-only writes. See the [Terraform procedure](terraform.md#review-and-apply-interactively)
before live inspection or deployment.
