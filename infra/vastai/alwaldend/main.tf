terraform {
  backend "http" {}
  required_providers {
    vastai = {
      source  = "alwaldend/vastai"
      version = "0.0.0-dev"
    }
    vault = {
      source  = "hashicorp/vault"
      version = ">= 5"
    }
  }
}

provider "vastai" {}

provider "vault" {
  skip_child_token = true
}

# Only group membership and entity names are used for resource addressing.
data "vault_generic_secret" "group" {
  path = "identity/group/name/${module.members.group_name}"
}

data "vault_generic_secret" "entity" {
  for_each = toset(coalesce(nonsensitive(jsondecode(data.vault_generic_secret.group.data_json).member_entity_ids), []))
  path     = "identity/entity/id/${each.key}"
}

module "members" {
  source = "../members"
  names  = [for entity in data.vault_generic_secret.entity : nonsensitive(jsondecode(entity.data_json).name)]
}

locals {
  configuration = jsondecode(file("${path.module}/../config.json"))
  internal = {
    for name in local.configuration.teams.alwaldend.api_keys :
    name => "alwaldend.com/vault1/approles/src_infra_vastai/vastai/alwaldend/${name}"
  }
  destinations = merge(local.internal, module.members.destinations)
}

resource "vastai_environment_variable" "environment" {
  for_each = local.configuration.environment_variables
  name     = each.key
  value    = each.value
}

resource "vastai_api_key" "keys" {
  for_each    = local.destinations
  name        = "infra_vastai_alwaldend_${each.key}"
  permissions = ""

  lifecycle {
    precondition {
      condition     = !contains(keys(local.internal), each.key) || !contains(keys(module.members.destinations), each.key)
      error_message = "A rental member cannot reuse an internal team key name."
    }
    precondition {
      condition     = can(regex("^[a-z][a-z0-9_]*$", each.key))
      error_message = "Invalid team key name: use lowercase letters, digits and underscores."
    }
  }
}

resource "vault_kv_secret_v2" "keys" {
  for_each = vastai_api_key.keys
  mount    = "secrets"
  name     = local.destinations[each.key]
  data_json = jsonencode({
    api_key = each.value.key
  })
  delete_all_versions = contains(keys(module.members.destinations), each.key)
}
