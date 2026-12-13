terraform {
  required_providers {
    vault = {
      source  = "hashicorp/vault"
      version = ">= 5"
    }
  }
}

variable "name" {
  type        = string
  description = "Name used for resources"
}

variable "member_entity_ids" {
  type        = list(string)
  description = "Entity ids for the entity group"
  default     = []
}

variable "member_group_ids" {
  type        = list(string)
  description = "Member group ids for the entity group"
  default     = []
}

variable "allow_member_secret_access" {
  type        = bool
  default     = false
  description = "Grant existing group members the role's own KV namespace policy; disabled for component roles by default."
}

variable "allow_group_lookup" {
  type        = bool
  default     = false
  description = "Allow the AppRole token to look up Vault identity groups."
}

variable "allow_entity_lookup" {
  type        = bool
  default     = false
  description = "Allow the AppRole token to look up Vault identity entities."
}

variable "policies" {
  type        = list(string)
  default     = []
  description = "Extra policies for the approle"
}

variable "transit_signing" {
  type = object({
    mount           = string
    certificate_key = string
    hash_algorithms = set(string)
  })
  default     = null
  description = "Optional role-scoped Transit signing using a key named after the AppRole and a public certificate in its KV subtree."
}

variable "backend" {
  type        = string
  description = "Backend for the approle"
}

variable "backend_accessor" {
  type        = string
  description = "Backend accessor for the approle"
}

variable "secrets" {
  type        = string
  description = "Secrets backend"
}

variable "sshpubkey" {
  type        = string
  default     = null
  description = "Public key"
}

variable "disable_yc_folder_policy" {
  type        = bool
  default     = false
  description = "If set, do not create a policy for Yandex Cloud"
}

variable "secret_id_num_uses" {
  type    = number
  default = 1
}

variable "secret_id_ttl" {
  type    = number
  default = 3600
}

variable "token_ttl" {
  type    = number
  default = 600
}

variable "token_max_ttl" {
  type    = number
  default = 600
}

locals {
  secret_path = "alwaldend.com/vault1/approles/${var.name}"
  yc_folder   = "yandex.cloud/org1/folders/${replace(var.name, "_", "-")}"
  metadata_parent_paths = [
    for depth in range(length(split("/", local.secret_path))) :
    join("/", concat([var.secrets, "metadata"], slice(split("/", local.secret_path), 0, depth)))
  ]
  metadata_navigation_paths = concat(
    flatten([for path in local.metadata_parent_paths : [path, "${path}/"]]),
    ["${var.secrets}/metadata/${local.secret_path}"],
  )
}

output "name" {
  description = "Name"
  value       = var.name
}

output "secret_path" {
  description = "Secret path for this approle"
  value       = local.secret_path
}

output "secret_mount" {
  description = "Secret mount"
  value       = var.secrets
}

output "group_id" {
  description = "Group id"
  value       = vault_identity_group.group.id
}

output "entity_id" {
  description = "Entity id"
  value       = vault_identity_entity.entity.id
}

resource "vault_policy" "yc_folder" {
  name   = "${var.name}_yc_folder"
  policy = <<EOT
    path "${var.secrets}/data/${local.yc_folder}/*" {
        capabilities = ["read"]
    }
    path "${var.secrets}/metadata/${local.yc_folder}/*" {
      capabilities = ["list"]
    }
EOT
}

resource "vault_policy" "approle_secrets" {
  name   = "${var.name}_approle_secrets"
  policy = <<EOT
    path "${var.secrets}/data/${local.secret_path}/*" {
       capabilities = ["create", "read", "update", "delete", "list", "patch"]
    }
    path "${var.secrets}/metadata/${local.secret_path}/*" {
      capabilities = ["list", "read", "update"]
    }
%{for path in var.allow_member_secret_access ? local.metadata_navigation_paths : []~}
    path "${path}" {
      capabilities = ["list"]
    }
%{endfor~}
EOT
}

resource "vault_policy" "transit_signing" {
  count = var.transit_signing == null ? 0 : 1
  name  = "${var.name}_transit_signing"

  policy = <<-EOT
    %{for algorithm in var.transit_signing.hash_algorithms~}
    path "${var.transit_signing.mount}/sign/${var.name}/${algorithm}" {
      capabilities = ["update"]
    }
    %{endfor~}
    path "${var.secrets}/data/${local.secret_path}/${var.transit_signing.certificate_key}" {
      capabilities = ["read"]
    }
  EOT
}

resource "vault_policy" "shared" {
  name   = "${var.name}_shared"
  policy = <<EOT
    path "${var.secrets}/data/+/+/shared/read/approle/${var.name}/*" {
        capabilities = ["read"]
    }
    path "${var.secrets}/metadata/+/+/shared/read/approle/${var.name}/*" {
      capabilities = ["list"]
    }
EOT
}

resource "vault_approle_auth_backend_role" "role" {
  depends_on         = [vault_identity_entity_alias.alias]
  backend            = var.backend
  role_name          = var.name
  role_id            = var.name
  secret_id_num_uses = var.secret_id_num_uses
  secret_id_ttl      = var.secret_id_ttl
  token_ttl          = var.token_ttl
  token_max_ttl      = var.token_max_ttl
  token_policies = concat(
    [vault_policy.shared.name],
    var.transit_signing == null ? [vault_policy.approle_secrets.name] : [],
    var.policies,
    var.allow_group_lookup ? ["allowed_group_lookup"] : [],
    var.allow_entity_lookup ? ["allowed_entity_lookup"] : [],
    vault_policy.transit_signing[*].name,
    var.disable_yc_folder_policy ? [] : [vault_policy.yc_folder.name],
  )
}

resource "vault_policy" "policy_approle" {
  name   = "${var.name}_approle"
  policy = <<EOT
    path "auth/${var.backend}/role/${vault_approle_auth_backend_role.role.role_name}/secret-id" {
        capabilities = ["update", "read"]
    }
    path "auth/${var.backend}/role/${vault_approle_auth_backend_role.role.role_name}/secret-id-accessor/destroy" {
        capabilities = ["update"]
    }
EOT
}

resource "vault_identity_entity" "entity" {
  name     = var.name
  policies = []
  metadata = {
    username  = var.name
    email     = "${var.name}@alwaldend.com"
    sshpubkey = var.sshpubkey
  }
}

resource "vault_identity_entity_alias" "alias" {
  name           = var.name
  mount_accessor = var.backend_accessor
  canonical_id   = vault_identity_entity.entity.id
}

resource "vault_identity_group" "group" {
  name = var.name
  type = "internal"
  policies = concat(
    [vault_policy.policy_approle.name],
    var.allow_member_secret_access ? [vault_policy.approle_secrets.name] : [],
  )
  member_group_ids = var.member_group_ids
  member_entity_ids = concat(
    var.member_entity_ids,
    [
      vault_identity_entity.entity.id,
    ]
  )
  metadata = {
  }
}
