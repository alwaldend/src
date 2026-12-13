mock_provider "vault" {}
mock_provider "routeros" {}
mock_provider "random" {}

override_data {
  target = data.vault_identity_entity.writer["one"]
  values = { entity_name = "src_infra_printers" }
}

override_data {
  target = data.vault_identity_entity.writer["two"]
  values = { entity_name = "src_projects_example" }
}

run "provision_members" {
  command = plan
  override_data {
    target = data.vault_identity_group.api_writer
    values = { member_entity_ids = ["one", "two"] }
  }

  assert {
    condition = toset([for user in routeros_system_user.writer : user.name]) == toset(["src_infra_printers", "src_projects_example"]) && alltrue([
      for user in routeros_system_user.writer : user.group == "src_infra_mikrotik_api_writer"
    ])
    error_message = "Each member needs a distinct login in the common writer group."
  }

  assert {
    condition = toset([for secret in vault_kv_secret_v2.writer : secret.name]) == toset([
      "alwaldend.com/vault1/shared/read/approle/src_infra_printers/mikrotik",
      "alwaldend.com/vault1/shared/read/approle/src_projects_example/mikrotik",
    ])
    error_message = "Publish credentials only under their respective AppRole paths."
  }
}

run "remove_member" {
  command = plan
  override_data {
    target = data.vault_identity_group.api_writer
    values = { member_entity_ids = ["two"] }
  }

  assert {
    condition     = keys(routeros_system_user.writer) == ["src_projects_example"] && keys(vault_kv_secret_v2.writer) == ["src_projects_example"]
    error_message = "A removed member must lose both the login and credential."
  }
}

run "remove_last_member" {
  command = plan
  override_data {
    target = data.vault_identity_group.api_writer
    values = { member_entity_ids = [] }
  }

  assert {
    condition     = length(routeros_system_user.writer) == 0 && length(vault_kv_secret_v2.writer) == 0
    error_message = "An empty group must leave no managed logins or credentials."
  }
}

run "reject_login_collision" {
  command = plan
  override_data {
    target = data.vault_identity_group.api_writer
    values = { member_entity_ids = ["website", "conflict"] }
  }
  override_data {
    target = data.vault_identity_entity.writer["website"]
    values = { entity_name = "src_projects_alwaldend_com" }
  }
  override_data {
    target = data.vault_identity_entity.writer["conflict"]
    values = { entity_name = "src_projects_alwaldend_com_dns" }
  }
  expect_failures = [routeros_system_user_group.api_writer]
}
