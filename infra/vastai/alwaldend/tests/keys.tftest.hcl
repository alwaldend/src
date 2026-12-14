mock_provider "vastai" {}
mock_provider "vault" {}

override_data {
  target = data.vault_generic_secret.group
  values = { data_json = "{\"member_entity_ids\":[\"one\",\"two\",\"vllm\"]}" }
}

override_data {
  target = data.vault_generic_secret.entity["one"]
  values = { data_json = "{\"name\":\"src_infra_image_gen\"}" }
}

override_data {
  target = data.vault_generic_secret.entity["two"]
  values = { data_json = "{\"name\":\"src_infra_llama\"}" }
}

override_data {
  target = data.vault_generic_secret.entity["vllm"]
  values = { data_json = "{\"name\":\"src_infra_vllm\"}" }
}

run "team_keys_and_environment" {
  command = apply

  assert {
    condition     = alltrue([for name, variable in vastai_environment_variable.environment : variable.value == local.configuration.environment_variables[name]]) && keys(vastai_environment_variable.environment) == keys(local.configuration.environment_variables)
    error_message = "The team must read all settings from the shared configuration."
  }

  assert {
    condition     = vastai_api_key.keys["rentals"].permissions == ""
    error_message = "Generated team keys must request default full access."
  }

  assert {
    condition     = vault_kv_secret_v2.keys["rentals"].name == "alwaldend.com/vault1/approles/src_infra_vastai/vastai/alwaldend/rentals"
    error_message = "Rental access must be stored separately from the operator-owned root team key."
  }

  assert {
    condition     = vastai_api_key.keys["image_gen"].name == "infra_vastai_alwaldend_image_gen" && vastai_api_key.keys["image_gen"].permissions == ""
    error_message = "The existing alwaldend root must own the dedicated image-generation key for the infrastructure component."
  }

  assert {
    condition     = vault_kv_secret_v2.keys["image_gen"].name == "alwaldend.com/vault1/approles/src_infra_image_gen/vastai" && jsondecode(vault_kv_secret_v2.keys["image_gen"].data_json).api_key == vastai_api_key.keys["image_gen"].key
    error_message = "The team root must store the generated key in the component AppRole namespace."
  }

  assert {
    condition     = vastai_api_key.keys["llama"].name == "infra_vastai_alwaldend_llama" && vastai_api_key.keys["llama"].permissions == ""
    error_message = "The llama rental must have its own team API key."
  }

  assert {
    condition     = vault_kv_secret_v2.keys["llama"].name == "alwaldend.com/vault1/approles/src_infra_llama/vastai" && jsondecode(vault_kv_secret_v2.keys["llama"].data_json).api_key == vastai_api_key.keys["llama"].key && vault_kv_secret_v2.keys["llama"].delete_all_versions
    error_message = "The team root must deliver the llama key to its exact Vault entry and own its cleanup."
  }

  assert {
    condition     = vastai_api_key.keys["vllm"].name == "infra_vastai_alwaldend_vllm" && vault_kv_secret_v2.keys["vllm"].name == "alwaldend.com/vault1/approles/src_infra_vllm/vastai" && jsondecode(vault_kv_secret_v2.keys["vllm"].data_json).api_key == vastai_api_key.keys["vllm"].key && vault_kv_secret_v2.keys["vllm"].delete_all_versions
    error_message = "The team root must deliver the vLLM key to its exact Vault entry and own its cleanup."
  }
}

run "replace_members" {
  command = apply
  override_data {
    target = data.vault_generic_secret.group
    values = { data_json = "{\"member_entity_ids\":[\"three\"]}" }
  }
  override_data {
    target = data.vault_generic_secret.entity["three"]
    values = { data_json = "{\"name\":\"src_infra_example\"}" }
  }
  assert {
    condition     = keys(vastai_api_key.keys) == ["example", "rentals"] && keys(vault_kv_secret_v2.keys) == ["example", "rentals"]
    error_message = "Removed members must lose both the team key and the delivery."
  }
  assert {
    condition     = vastai_api_key.keys["example"].name == "infra_vastai_alwaldend_example" && vault_kv_secret_v2.keys["example"].name == "alwaldend.com/vault1/approles/src_infra_example/vastai" && vault_kv_secret_v2.keys["example"].delete_all_versions && !vault_kv_secret_v2.keys["rentals"].delete_all_versions
    error_message = "A new member must get its own key and exact destination without changing rental-test cleanup."
  }
}

run "empty_group" {
  command = apply
  override_data {
    target = data.vault_generic_secret.group
    values = { data_json = "{\"member_entity_ids\":[]}" }
  }
  assert {
    condition     = keys(vastai_api_key.keys) == ["rentals"] && keys(vault_kv_secret_v2.keys) == ["rentals"]
    error_message = "An empty group must retain only the internal key."
  }
}

run "reject_internal_collision" {
  command = plan
  override_data {
    target = data.vault_generic_secret.entity["one"]
    values = { data_json = "{\"name\":\"src_infra_rentals\"}" }
  }
  expect_failures = [vastai_api_key.keys["rentals"]]
}
