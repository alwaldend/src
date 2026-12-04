terraform {
  backend "http" {}
}

module "repositories" {
  source = "../../repos/tf"
}

locals {
  destination_repositories = {
    github = module.repositories.github_repositories
    gitlab = module.repositories.gitlab_repositories
  }
  mirror_vault_prefix = "alwaldend.com/vault1/approles/src_infra_dc1_forgejo1/push_mirrors"
}

module "push_mirrors" {
  source = "../../../projects/tf_modules/forgejo_push_mirror"

  mirrors = {
    for key, mirror in module.repositories.forgejo_push_mirrors : key => {
      repository_key = mirror.repository
      repository     = "${module.repositories.forgejo_repositories[mirror.repository].organization}/${module.repositories.forgejo_repositories[mirror.repository].name}"
      forge          = mirror.forge
      url_from_vault = mirror.url_from_vault
      destination = mirror.url_from_vault ? "" : try(
        "${local.destination_repositories[mirror.forge][mirror.repository].organization}/${local.destination_repositories[mirror.forge][mirror.repository].name}",
        null,
      )
      username      = mirror.username
      vault_path    = "${local.mirror_vault_prefix}/${mirror.vault_key}"
      branch_filter = "${try(module.repositories.forgejo_repositories[mirror.repository].default_branch, "")},releases/*"
    }
  }
}
