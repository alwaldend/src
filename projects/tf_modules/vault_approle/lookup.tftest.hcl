mock_provider "vault" {}

variables {
  name                     = "fixture"
  backend                  = "approle"
  backend_accessor         = "auth_approle_fixture"
  secrets                  = "secrets"
  disable_yc_folder_policy = true
  policies                 = ["custom"]
}

run "defaults" {
  command = plan
  assert {
    condition     = toset(vault_approle_auth_backend_role.role.token_policies) == toset(["fixture_shared", "fixture_approle_secrets", "custom"])
    error_message = "Unconfigured roles must retain their original policies."
  }
}

run "group_only" {
  command = plan
  variables { allow_group_lookup = true }
  assert {
    condition     = contains(vault_approle_auth_backend_role.role.token_policies, "allowed_group_lookup") && !contains(vault_approle_auth_backend_role.role.token_policies, "allowed_entity_lookup")
    error_message = "Group lookup must be selectable independently."
  }
}

run "entity_only" {
  command = plan
  variables { allow_entity_lookup = true }
  assert {
    condition     = contains(vault_approle_auth_backend_role.role.token_policies, "allowed_entity_lookup") && !contains(vault_approle_auth_backend_role.role.token_policies, "allowed_group_lookup")
    error_message = "Entity lookup must be selectable independently."
  }
}

run "both" {
  command = plan
  variables {
    allow_group_lookup  = true
    allow_entity_lookup = true
  }
  assert {
    condition = toset(vault_approle_auth_backend_role.role.token_policies) == toset([
      "fixture_shared", "fixture_approle_secrets", "custom", "allowed_group_lookup", "allowed_entity_lookup",
    ])
    error_message = "Both lookups must coexist with caller policies."
  }
  assert {
    condition     = toset(vault_identity_group.group.policies) == toset(["fixture_approle"])
    error_message = "The bootstrap group must not inherit role lookup grants."
  }
}
