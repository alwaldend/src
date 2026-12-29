mock_provider "vastai" {}
mock_provider "vault" {}

# The provider acceptance suite covers the real marketplace query.
override_module {
  target  = module.offer
  outputs = { id = 17 }
}

override_resource {
  target = vastai_instance.llama
  values = {
    id           = "91"
    public_ip    = "203.0.113.2"
    ssh_host     = "203.0.113.1"
    ssh_port     = 22001
    mapped_ports = { "7860/tcp" = 27860, "22/tcp" = 22123 }
  }
}

run "reject_incomplete_assignment" {
  command = plan
  override_resource {
    target          = vastai_instance.llama
    override_during = plan
    values = {
      public_ip    = "203.0.113.2"
      ssh_host     = "203.0.113.1"
      ssh_port     = 22001
      mapped_ports = { "7860/tcp" = 27860 }
    }
  }
  expect_failures = [vault_pki_secret_backend_cert.rental]
}

# Terraform runs local-exec even on an overridden terraform_data resource.
# Limit apply to the offline credentials and check delivery dependencies at plan.
run "issue_credentials" {
  command = apply
  plan_options {
    target = [vault_kv_secret_v2.web, vault_pki_secret_backend_cert.rental]
  }

  assert {
    condition = (
      vastai_instance.llama.offer_id == 17 &&
      vastai_instance.llama.runtype == "args" &&
      vastai_instance.llama.wait_for_ip && vastai_instance.llama.wait_for_port == "7860/tcp" &&
      startswith(vastai_instance.llama.docker_options, "-p 22:22 -p 7860:7860 -e LLAMA_BOOT=") &&
      jsondecode(base64decode(split("LLAMA_BOOT=", vastai_instance.llama.docker_options)[1])) == jsondecode(jsonencode({
        args = local.arguments, assets = local.assets
      })) &&
      !strcontains(vastai_instance.llama.docker_options, random_password.web.result) &&
      strcontains(output.ssh_forward_command, "-p 22123 root@'203.0.113.2'")
    )
    error_message = "Rent the selected offer, launch the public profile and wait for SSH and HTTPS."
  }

  assert {
    condition     = tolist(vault_pki_secret_backend_cert.rental.ip_sans) == tolist(["203.0.113.2"]) && vault_pki_secret_backend_cert.rental.exclude_cn_from_sans && vault_pki_secret_backend_cert.rental.auto_renew
    error_message = "The renewable certificate must cover the public IP, not the SSH host."
  }

  assert {
    condition     = vault_kv_secret_v2.web.name == "alwaldend.com/vault1/approles/src_infra_llama/web" && vault_kv_secret_v2.web.delete_all_versions
    error_message = "The web login must use the llama Vault namespace and be deleted with the rental."
  }

  assert {
    condition     = jsondecode(vault_kv_secret_v2.web.data_json).username == "llama" && jsondecode(vault_kv_secret_v2.web.data_json).password == random_password.web.result && can(regex("^[A-Za-z0-9]{64}$", random_password.web.result))
    error_message = "Vault must retain the 64-character alphanumeric password used by the HTTPS proxy."
  }

}

run "publish_https_with_vault_login" {
  command = plan

  assert {
    condition = (
      local.proxy.http.services.llama.loadBalancer.servers[0].url == "http://127.0.0.1:18000" &&
      local.proxy.http.services.llama.loadBalancer.healthCheck.path == "/health" &&
      local.proxy.http.routers.llama.middlewares == ["login"] &&
      local.proxy.http.routers.llama.entryPoints == ["https"]
    )
    error_message = "The HTTPS router must authenticate requests and check the loopback server."
  }

  assert {
    condition     = local.proxy.http.middlewares.login.basicAuth.removeHeader && local.proxy.http.middlewares.login.basicAuth.users == ["llama:${random_password.web.bcrypt_hash}"] && local.proxy.tls.stores.default.defaultCertificate.keyFile == vault_pki_secret_backend_cert.rental.private_key && !strcontains(jsonencode(local.proxy), random_password.web.result)
    error_message = "Traefik needs the Vault key and a bcrypt login without the cleartext password."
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
    condition     = local.disk_gb == 100 && local.max_hourly_price == null && strcontains(join(" ", local.arguments), "-ngl all") && strcontains(join(" ", local.arguments), "-c 524288 -np 2") && local.model_identifier == "AtomicChat/Qwen4-35B-A3B-Uncensored-GGUF:AD-Q5_K_M"
    error_message = "Omitting the model input must select the deployment configuration's default profile."
  }
}

run "select_qwen4_q8_profile" {
  command = plan
  variables { model = "atomicchat-qwen4-q8" }

  assert {
    condition = (
      strcontains(join(" ", local.arguments), "-hf AtomicChat/Qwen4-35B-A3B-Uncensored-GGUF:Q8_0 ") &&
      strcontains(join(" ", local.arguments), "-c 262144 -np 1") &&
      local.assets == [local.profiles["atomicchat-qwen4"].projector, local.profiles["atomicchat-qwen4"].lora] &&
      strcontains(join(" ", local.arguments), "--mmproj ${local.assets[0].path} --lora ${local.assets[1].path}")
    )
    error_message = "The single-session Q8 profile must retain Qwen4 vision and repair."
  }
}

run "custom_qwen4_q8_context" {
  command = plan
  variables {
    model        = "atomicchat-qwen4-q8"
    context_size = 131072
  }
  assert {
    condition     = strcontains(join(" ", local.arguments), "-c 131072 -np 1")
    error_message = "Q8 must give the requested context to one slot."
  }
}

run "direct_qwen4_quantization" {
  command = plan
  variables { model = "AtomicChat/Qwen4-35B-A3B-Uncensored-GGUF:Q8_0" }
  assert {
    condition     = local.model_identifier == var.model && length(local.assets) == 2 && strcontains(join(" ", local.arguments), "-c 524288 -np 2")
    error_message = "Direct identifiers must keep the original repository settings."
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
    condition     = local.model_identifier == var.model && local.disk_gb == 100 && local.max_hourly_price == null && strcontains(join(" ", local.arguments), "-ngl all") && strcontains(join(" ", local.arguments), "-c 524288 -np 2")
    error_message = "A custom Hugging Face identifier must pass through unchanged."
  }
}

run "select_deepseek_profile" {
  command = plan
  variables { model = "deepseek" }

  assert {
    condition     = local.model_identifier == "AtomicChat/DeepSeek-V4.1-Flash-1214-Uncensored-GSQ-RCO-GGUF:IQ2_XXS" && local.disk_gb == 350 && local.max_hourly_price == 1.05 && strcontains(join(" ", local.arguments), "--cpu-moe --threads 12 --moe-cache-mib 28672 --ubatch-size 2048 --reasoning off --cache-ram 0") && strcontains(join(" ", local.arguments), "-c 262144 -np 1")
    error_message = "DeepSeek must select IQ2_XXS with 350 GB of disk."
  }
}

run "select_deepseek_repository" {
  command = plan
  variables { model = "AtomicChat/DeepSeek-V4.1-Flash-1214-Uncensored-GSQ-RCO-GGUF" }

  assert {
    condition     = local.disk_gb == 350 && local.max_hourly_price == 1.05 && strcontains(join(" ", local.arguments), "--cpu-moe --threads 12 --moe-cache-mib 28672 --ubatch-size 2048 --reasoning off --cache-ram 0") && strcontains(join(" ", local.arguments), "-c 262144 -np 1")
    error_message = "Direct DeepSeek selection must also request 350 GB."
  }
}

run "default_worker" {
  command = plan
  assert {
    condition     = startswith(local.image, "docker.io/alwaldend/infra_llama:b") && length(local.assets) == 2 && strcontains(join(" ", local.arguments), "--host 127.0.0.1 --port 18000") && strcontains(join(" ", local.arguments), "--mmproj /workspace/mmproj-Qwen4-35B-A3B-F16.gguf") && strcontains(join(" ", local.arguments), "--lora /workspace/Qwen4-35B-A3B-Uncensored-Repair-LoRA.gguf")
    error_message = "The worker must start Qwen with the projector and repair adapter on loopback."
  }
}

run "direct_muse" {
  command = plan
  variables {
    model        = "AtomicChat/Muse-Glimmer-1.5-30B-Uncensored-GGUF:Q5_K_M"
    context_size = 4096
  }
  assert {
    condition     = length(local.assets) == 1 && strcontains(join(" ", local.arguments), "--image-max-tokens 4096") && strcontains(join(" ", local.arguments), "-c 8192 -np 2") && !strcontains(join(" ", local.arguments), "--lora")
    error_message = "Direct Muse selection must honor per-slot context and use only its projector."
  }
}

run "no_implicit_adapter" {
  command = plan
  variables { model = "other/custom:Q4" }
  assert {
    condition     = length(local.assets) == 0 && strcontains(join(" ", local.arguments), "--no-mmproj") && !strcontains(join(" ", local.arguments), "--lora")
    error_message = "A custom repository must not inherit Qwen assets."
  }
}

run "reject_unknown_profile" {
  command = plan
  variables { model = "misspelled" }
  expect_failures = [var.model]
}

run "reject_retired_image" {
  command = plan
  variables { image = "docker.io/alwaldend/llama:b13578" }
  expect_failures = [var.image]
}

run "use_forgejo_image" {
  command = plan
  variables { image = "forgejo.alwaldend.com/alwaldend/infra_llama:b13578-ssh1" }
  assert {
    condition     = vastai_instance.llama.image == var.image
    error_message = "The rental must accept the Forgejo release."
  }
}

run "reject_managed_ssh_worker" {
  command = plan
  variables { image = "docker.io/alwaldend/infra_llama:b13578" }
  expect_failures = [var.image]
}
