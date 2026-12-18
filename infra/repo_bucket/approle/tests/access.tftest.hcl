mock_provider "vault" {
  mock_data "vault_identity_group" {
    defaults = { group_id = "admin-group" }
  }
  mock_data "vault_identity_entity" {
    defaults = { entity_id = "reader-id" }
  }
}

run "host_deployment_reader" {
  command = plan

  assert {
    condition = (
      toset(keys(data.vault_identity_entity.reader)) == toset(["src_infra_dev"]) &&
      toset(vault_identity_group.readers.member_entity_ids) == toset(["reader-id"]) &&
      toset(vault_identity_group.readers.policies) == toset([vault_policy.client["readers"].name])
    )
    error_message = "Only the deployment AppRole should receive the host mount reader key by default."
  }
}

run "opt_in_readers" {
  command = plan
  variables {
    reader_names = []
  }

  assert {
    condition = (
      length(vault_identity_group.readers.member_entity_ids) == 0 &&
      length(vault_identity_group.readers.member_group_ids) == 0 &&
      toset(vault_identity_group.readers.policies) == toset([vault_policy.client["readers"].name])
    )
    error_message = "An empty reader list must remove all members, with access only to the read-only key."
  }

  assert {
    condition = (
      data.vault_identity_group.operators.group_name == "global_admins" &&
      toset(vault_identity_group.admins.member_group_ids) == toset(["admin-group"]) &&
      toset(vault_identity_group.admins.policies) == toset([vault_policy.client["global_admins"].name])
    )
    error_message = "Only global admins should inherit the bucket-wide writer credential."
  }

  assert {
    condition = alltrue([for name in ["readers", "global_admins"] :
      trimspace(vault_policy.client[name].policy) == trimspace(<<-EOT
        path "secrets/data/alwaldend.com/vault1/approles/src_infra_repo_bucket/${name}" {
          capabilities = ["read"]
        }
      EOT
      )
    ])
    error_message = "Each group must read exactly its own S3 credential."
  }
}

run "add_reader" {
  command = plan
  variables {
    reader_names = ["example"]
  }

  assert {
    condition = (
      toset(vault_identity_group.readers.member_entity_ids) == toset(["reader-id"]) &&
      length(vault_identity_group.admins.member_entity_ids) == 0
    )
    error_message = "An explicitly named reader must join only the read-only group."
  }
}

run "isolated_writers" {
  command = plan
  assert {
    condition = length(vault_identity_entity.writer) == 8 && alltrue([for name, writer in vault_identity_entity.writer :
      writer.name == "src_repo_writer_${name}" &&
      writer.metadata.repo_bucket_prefix == local.writers[name] &&
      toset(vault_approle_auth_backend_role.writer[name].token_policies) == toset([vault_policy.writer[name].name]) &&
      trimspace(vault_policy.writer[name].policy) == "path \"secrets/data/alwaldend.com/vault1/approles/src_infra_repo_bucket/writers/${name}\" { capabilities = [\"read\"] }"
    ])
    error_message = "Each project needs a separate role and a single key read grant."
  }

  assert {
    condition = (
      try(vault_identity_entity.writer["media"].metadata.repo_bucket_prefix, "") == "src/projects/media" &&
      alltrue([for writer in vault_identity_entity.writer : !startswith(writer.metadata.repo_bucket_prefix, "src/projects/media/")])
    )
    error_message = "Media needs one project writer without overlapping production writers."
  }
}
