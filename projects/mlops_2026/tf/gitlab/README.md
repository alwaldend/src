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

The `module_3` project starts empty in the token account's namespace. Push
`master` as the first branch. Internal visibility lets authenticated non-external users
clone the project. Terraform grants direct Reporter membership to active
Maintainers and Owners of `mlops-yandex-practicum`. Each plan refreshes the
group roles. Review any resulting membership additions or removals before apply.

The `master` branch protection permits Maintainers and Owners to push and
merge, with force pushes disabled. Adopt any protection GitLab creates on the
first push through a Terraform import before applying the rule.

GitLab looks for `projects/mlops_2026/module_3/.gitlab-ci.yaml` relative to the
root of the repository. The course branch must include that file to run the
custom pipeline.

Apply the [project AppRole](../../approle/README.md) before enabling the
[Forgejo push mirror](../../../../infra/forgejo/tf_mirrors/README.md). The
GitLab provider manages a project access token with Maintainer access and
the `write_repository` scope. Newly issued token values are retained in the
administrator-only Terraform state. Terraform writes the token and the
project's HTTPS clone URL to the dedicated Forgejo record using the Vault
provider's write-only argument.

To recreate the token, apply the project AppRole first so the provider can
update the Vault secret. Review the project token replacement and the Vault
update in the GitLab apply plan.

```sh
bazel run //projects/mlops_2026/tf/gitlab:tf.apply -- \
  -replace=gitlab_project_access_token.module_3_mirror
```

Then use the [mirror replacement command](../../../../infra/forgejo/tf_mirrors/README.md#replace-a-mirror-credential)
with the catalog key `alwaldend/src:gitlab_mlops_module_3`.

### S3 CI/CD variables

The project AppRole's `module_3/s3` Vault record supplies S3 settings and
credentials to Module 3 pipelines. Terraform configures masked, hidden
environment variables for protected refs and treats their values as sensitive.
The mapping is declared in [module_3.tf](module_3.tf).

The AWS CLI reads its endpoint, region and credentials from the environment.
Use `AWS_S3_BUCKET` in the path. Rclone can reuse the same credential variables
with environment authentication and takes the endpoint and region through its
S3 settings.

```sh
aws s3 ls "s3://$AWS_S3_BUCKET"

RCLONE_S3_ENV_AUTH=true \
  RCLONE_S3_ENDPOINT="$AWS_ENDPOINT_URL" \
  RCLONE_S3_REGION="$AWS_DEFAULT_REGION" \
  rclone lsf ":s3,provider=Other:$AWS_S3_BUCKET"
```
