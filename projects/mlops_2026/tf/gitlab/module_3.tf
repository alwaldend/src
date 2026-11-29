resource "gitlab_project" "module_3" {
  name             = "module_3"
  path             = "module_3"
  visibility_level = "internal"
  default_branch   = "master"
  import_url       = "https://github.com/alwaldend/src.git"
  ci_config_path   = "projects/mlops_2026/module_3/.gitlab-ci.yaml"

  lifecycle {
    prevent_destroy = true
  }
}

resource "gitlab_branch_protection" "module_3_default" {
  project            = gitlab_project.module_3.id
  branch             = gitlab_project.module_3.default_branch
  push_access_level  = "maintainer"
  merge_access_level = "maintainer"
  allow_force_push   = false

  lifecycle {
    prevent_destroy = true
  }
}

data "gitlab_group" "mlops_yandex_practicum" {
  full_path = "mlops-yandex-practicum"
}

resource "gitlab_project_share_group" "module_3_practicum" {
  project      = gitlab_project.module_3.id
  group_id     = data.gitlab_group.mlops_yandex_practicum.group_id
  group_access = "reporter"
}
