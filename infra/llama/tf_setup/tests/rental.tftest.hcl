mock_provider "vastai" {}
mock_provider "vault" {}

# The shared rental module has provider CLI acceptance coverage. Terraform's
# mock provider cannot populate the nested offer list from a test fixture.
override_module {
  target = module.llama
  outputs = {
    instance_id         = null
    ssh_forward_command = null
    local_url           = null
    https_url           = "https://203.0.113.2:27860"
  }
}

variables {
  image = "vastai/llama-cpp:b13171-mix-036ab38-cuda-12.9"
}

run "publish_https_with_vault_login" {
  command = apply

  assert {
    condition     = vault_kv_secret_v2.web.name == "alwaldend.com/vault1/approles/src_infra_llama/web" && vault_kv_secret_v2.web.delete_all_versions
    error_message = "The web login must use the llama Vault namespace and be deleted with the rental."
  }

  assert {
    condition     = jsondecode(vault_kv_secret_v2.web.data_json).username == "llama" && jsondecode(vault_kv_secret_v2.web.data_json).password == random_password.web.result && can(regex("^[A-Za-z0-9]{64}$", random_password.web.result))
    error_message = "Vault must retain the 64-character alphanumeric password used by the HTTPS proxy."
  }

  assert {
    condition     = jsondecode(vault_kv_secret_v2.endpoint.data_json).https_url == output.https_url && vault_kv_secret_v2.endpoint.delete_all_versions
    error_message = "The endpoint record must track the observed HTTPS URL and be deleted with the rental."
  }

  assert {
    condition     = output.https_url == "https://203.0.113.2:27860" && output.credentials_path == "secrets/alwaldend.com/vault1/approles/src_infra_llama/web"
    error_message = "The root must publish the HTTPS endpoint and the Vault reference."
  }
}

run "reject_unpinned_image" {
  command = plan
  variables { image = "vastai/llama-cpp:latest" }
  expect_failures = [var.image]
}

run "reject_fractional_context" {
  command = plan
  variables { context_size = 131072.5 }
  expect_failures = [var.context_size]
}

run "select_configured_default_model" {
  command = plan

  assert {
    condition     = local.disk_gb == 100 && local.max_hourly_price == null && local.gpu_arguments == "-ngl all" && local.model_identifier == local.profile_identifiers[local.configuration.model_profile]
    error_message = "Omitting the model input must select the deployment configuration's default profile."
  }
}

run "select_muse_glimmer_model_profile" {
  command = plan
  variables { model = "muse-glimmer" }

  assert {
    condition     = local.model_identifier == "AtomicChat/Muse-Glimmer-1.5-30B-Uncensored-GGUF:Q4_K_M"
    error_message = "The Muse Glimmer profile must select the baked Q4_K_M model."
  }
}

run "select_kujira_model_profile" {
  command = plan
  variables { model = "kujira-qwen4" }

  assert {
    condition     = local.model_identifier == "Kujira/Qwen4-35B-A3B-CHiPS-Abliterated-GGUF:UD-Q4_K_M"
    error_message = "The Kujira profile must resolve to the published UD-Q4_K_M model."
  }
}

run "select_custom_model_identifier" {
  command = plan
  variables { model = "example/Example-GGUF:Q4_K_M" }

  assert {
    condition     = local.model_identifier == var.model && local.disk_gb == 100 && local.max_hourly_price == null && local.gpu_arguments == "-ngl all"
    error_message = "A custom Hugging Face identifier must pass through unchanged."
  }
}

run "select_deepseek_profile" {
  command = plan
  variables { model = "deepseek" }

  assert {
    condition     = local.model_identifier == "AtomicChat/DeepSeek-V4.1-Flash-1214-Uncensored-GSQ-RCO-GGUF:IQ2_XXS" && local.disk_gb == 350 && local.max_hourly_price == 1.05 && local.gpu_arguments == "-ngl all --cpu-moe"
    error_message = "DeepSeek must select IQ2_XXS with 350 GB of disk."
  }
}

run "select_deepseek_repository" {
  command = plan
  variables { model = "AtomicChat/DeepSeek-V4.1-Flash-1214-Uncensored-GSQ-RCO-GGUF" }

  assert {
    condition     = local.disk_gb == 350 && local.max_hourly_price == 1.05 && local.gpu_arguments == "-ngl all --cpu-moe"
    error_message = "Direct DeepSeek selection must also request 350 GB."
  }
}
