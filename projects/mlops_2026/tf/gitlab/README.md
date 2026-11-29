---
title: MLOps GitLab Terraform
---

This Terraform root targets the course GitLab API at
`mlops-rc.gitlab.yandexcloud.net`. It starts with the provider and Vault-backed
HTTP state configured.

The account identified by the Vault token gets two public SSH keys. The
Vault `simeonwarrenbot` key uses GitLab's default authentication and signing
scope. Terraform reads `metadata.sshpubkey` directly from the
[Vault entity](../../../../infra/vault/tf/user_simeonwarrenbot.tf) using the
project AppRole's exact-path read grant.
The Forgejo instance key uses signing only. Forgejo setup publishes it
to the public-only KV record beside its private key record. The GitLab
AppRole can read the public record. Terraform enrolls the key through the
GitLab API at apply time.
Terraform tracks enrollment, and GitLab owns subsequent removal or drift
reconciliation for that signing-only key.

Once a Vault administrator has applied the
[dedicated AppRole and read grant](../../approle/README.md),
run this from the repository root using a Vault identity authorized to bootstrap
the role. Paste a GitLab token with the `api` scope and permissions for the
resources Terraform will manage.

```bash
(
  set +x
  unset mlops_gitlab_token
  IFS= read -r -s -p 'MLOps GitLab API token: ' mlops_gitlab_token || exit 1
  printf '\n' >&2
  [ -n "$mlops_gitlab_token" ] || exit 1
  printf '%s' "$mlops_gitlab_token" |
    bazel run //projects/mlops_2026/tf/gitlab:vault.kv_put -- \
      alwaldend.com/vault1/approles/src_projects_mlops_2026_gitlab/gitlab gitlab_token=-
)
```

The credential is stored as a single-field KV entry. Repeating the command
replaces that entry with the new token. Terraform receives it as `GITLAB_TOKEN`.

```sh
bazel run //projects/mlops_2026/tf/gitlab:tf.plan
```

## Module 3 repository

The `module_3` project uses the token account's namespace and imports
[`alwaldend/src`](https://github.com/alwaldend/src) once, retaining its
`master` default branch. Internal visibility lets authenticated non-external users
clone the project. The project is shared with `mlops-yandex-practicum` at
a maximum role of Reporter. Members with a lower role in the invited group
retain that lower role through the share.

The `master` branch permits Maintainers and Owners to push and merge, with force
pushes disabled. If the project already exists, adopt its project and branch
protection through Terraform imports before applying.

GitLab looks for `projects/mlops_2026/module_3/.gitlab-ci.yaml` relative to the
root of the repository. The course branch must include that file to run the
custom pipeline.
