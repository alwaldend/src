terraform {
  required_providers {
    routeros = {
      source  = "terraform-routeros/routeros"
      version = "1.99.1"
    }
    vault = {
      source  = "hashicorp/vault"
      version = "5.8.0"
    }
    random = {
      source  = "hashicorp/random"
      version = "3.9.1"
    }
  }
}

provider "routeros" {}

provider "vault" {
  skip_child_token = true
}

data "vault_identity_group" "api_writer" {
  group_name = "src_infra_mikrotik_api_writer"
}

data "vault_identity_entity" "writer" {
  for_each  = toset(data.vault_identity_group.api_writer.member_entity_ids)
  entity_id = each.key
}

locals {
  # Preserve the website's existing login across the migration.
  login_names = { src_projects_alwaldend_com = "src_projects_alwaldend_com_dns" }
  writers = {
    for entity in data.vault_identity_entity.writer :
    entity.entity_name => lookup(local.login_names, entity.entity_name, entity.entity_name)
  }
}

resource "routeros_system_user_group" "api_writer" {
  name    = data.vault_identity_group.api_writer.group_name
  comment = "tf[infra/mikrotik/accounts]: router-wide API writers"
  policy  = ["api", "read", "rest-api", "write"]

  lifecycle {
    precondition {
      condition     = length(distinct(values(local.writers))) == length(local.writers)
      error_message = "RouterOS logins must be unique."
    }
    precondition {
      condition     = alltrue([for name in keys(local.writers) : can(regex("^src_[a-z0-9_]+$", name))])
      error_message = "Only repository AppRoles may be API writers."
    }
  }
}

resource "random_password" "writer" {
  for_each = local.writers
  length   = 32
  special  = false
}

resource "routeros_system_user" "writer" {
  for_each = local.writers
  name     = each.value
  group    = routeros_system_user_group.api_writer.name
  password = random_password.writer[each.key].result
  comment  = "tf[infra/mikrotik/accounts]: ${each.key}"
  disabled = false
}

resource "vault_kv_secret_v2" "writer" {
  for_each = local.writers
  mount    = "secrets"
  name     = "alwaldend.com/vault1/shared/read/approle/${each.key}/mikrotik"
  data_json = jsonencode({
    username = routeros_system_user.writer[each.key].name
    password = random_password.writer[each.key].result
  })
  delete_all_versions = false
}
