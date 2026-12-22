mock_provider "vault" {}

run "writer_credential_only" {
  command = plan

  assert {
    condition     = vault_identity_group.writers.name == "src_infra_docker_writers" && toset(vault_identity_group.writers.policies) == toset([vault_policy.writer_read.name])
    error_message = "The writers group must grant only the upload credential policy."
  }

  assert {
    condition = jsondecode(vault_policy.writer_read.policy) == {
      path = {
        "secrets/data/alwaldend.com/vault1/approles/src_infra_docker/writer" = {
          capabilities = ["read"]
        }
      }
    }
    error_message = "Image publishers may only read the writer secret."
  }
}

run "images_publisher" {
  command = plan

  override_data {
    target = data.vault_identity_entity.images
    values = { entity_id = "images-id" }
  }

  assert {
    condition     = data.vault_identity_entity.images.entity_name == "src_infra_images" && toset(vault_identity_group.writers.member_entity_ids) == toset(["images-id"])
    error_message = "Only the Images AppRole should inherit the writer credential."
  }
}
