resource "gitlab_project" "module_3" {
  name             = "module_3"
  path             = "module_3"
  visibility_level = "internal"
  ci_config_path   = "projects/mlops_2026/module_3/.gitlab-ci.yaml"

  skip_wait_for_default_branch_protection = true

  lifecycle {
    prevent_destroy = true
  }
}

resource "gitlab_branch_protection" "module_3_default" {
  project            = gitlab_project.module_3.id
  branch             = "master"
  push_access_level  = "maintainer"
  merge_access_level = "maintainer"
  allow_force_push   = false

  lifecycle {
    prevent_destroy = true
  }
}

data "gitlab_group_membership" "mlops_yandex_practicum" { # trufflehog:ignore Terraform data source label for the GitLab course group.
  full_path = "mlops-yandex-practicum"                    # trufflehog:ignore GitLab group namespace used by the Terraform data source.
  inherited = true
}

resource "gitlab_project_membership" "module_3_practicum" {
  for_each = {
    for member in data.gitlab_group_membership.mlops_yandex_practicum.members : # trufflehog:ignore Terraform data source label for the GitLab course group.
    tostring(member.id) => member
    if member.state == "active" && contains(["maintainer", "owner"], member.access_level)
  }

  project      = gitlab_project.module_3.id
  user_id      = each.value.id
  access_level = "reporter"
}

resource "gitlab_project_access_token" "module_3_mirror" {
  project      = gitlab_project.module_3.id
  name         = "forgejo-push-mirror"
  access_level = "maintainer"
  scopes       = ["write_repository"]
  expires_at   = "2027-05-28"

  lifecycle {
    create_before_destroy = true
  }
}

resource "vault_kv_secret_v2" "module_3_mirror" {
  mount = "secrets"
  name  = "alwaldend.com/vault1/approles/src_infra_dc1_forgejo1/push_mirrors/gitlab_mlops_module_3"

  data_json_wo = jsonencode({
    token      = gitlab_project_access_token.module_3_mirror.token
    remote_url = sensitive(gitlab_project.module_3.http_url_to_repo)
    expires_at = gitlab_project_access_token.module_3_mirror.expires_at
  })
  data_json_wo_version = tonumber(split(":", gitlab_project_access_token.module_3_mirror.id)[1])
}

data "vault_kv_secret_v2" "module_3_s3" {
  mount = "secrets"
  name  = "alwaldend.com/vault1/approles/src_projects_mlops_2026_gitlab/module_3/s3"
}

resource "gitlab_project_variable" "module_3_s3" {
  for_each = {
    AWS_ENDPOINT_URL      = "endpoint_url"
    AWS_DEFAULT_REGION    = "region"
    AWS_S3_BUCKET         = "bucket"
    AWS_ACCESS_KEY_ID     = "access_key_id"
    AWS_SECRET_ACCESS_KEY = "secret_access_key"
  }

  project       = gitlab_project.module_3.id
  key           = each.key
  value         = sensitive(data.vault_kv_secret_v2.module_3_s3.data[each.value])
  variable_type = "env_var"
  raw           = true
  masked        = true
  hidden        = true
  protected     = true
}
