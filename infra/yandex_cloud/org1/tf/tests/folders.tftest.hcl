mock_provider "yandex" {}

mock_provider "vault" {
  mock_data "vault_identity_group" {
    defaults = { member_entity_ids = ["member-id"] }
  }
}

override_data {
  target = data.vault_identity_entity.approles_entities["member-id"]
  values = { entity_name = "existing_member" }
}

variables {
  cloud_id           = "fixture-cloud"
  folder_id          = "fixture-folder"
  service_account_id = "fixture-account"
}

run "preserve_group_and_standalone_folders" {
  command = plan

  assert {
    condition = toset(keys(module.approle_folders)) == toset([
      "existing_member",
      "src_infra_images",
      "src_infra_repo_bucket",
    ])
    error_message = "Keep group and Images folders and include the repository bucket outside the group."
  }
}
