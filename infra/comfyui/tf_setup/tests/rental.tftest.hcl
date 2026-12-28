# Exercise the worker launch and Vault contract without renting capacity.
mock_provider "vault" {
  mock_data "vault_kv_secret_v2" {
    defaults = { data = { token = "fixture-model-token" } }
  }
}
mock_provider "vastai" {}

# The provider acceptance suite covers the real marketplace query.
override_module {
  target  = module.offer
  outputs = { id = 17 }
}

override_resource {
  target = vastai_instance.comfyui
  values = {
    id           = "71"
    public_ip    = "203.0.113.2"
    mapped_ports = { "7860/tcp" = 27860, "22/tcp" = 31234 }
  }
}

run "reject_incomplete_assignment" {
  command = plan
  override_resource {
    target          = vastai_instance.comfyui
    override_during = plan
    values = {
      public_ip    = "203.0.113.2"
      mapped_ports = { "7860/tcp" = 27860 }
    }
  }
  expect_failures = [vault_pki_secret_backend_cert.rental]
}

# Limit mocked applies to issuance. Never run the SSH provisioner in tests.
run "vault_backed_login" {
  command = apply
  plan_options {
    target = [vault_pki_secret_backend_cert.rental]
  }
  assert {
    condition     = jsondecode(vault_kv_secret_v2.web.data_json).password == random_password.web.result && jsondecode(vault_kv_secret_v2.web.data_json).username == local.configuration.web_username
    error_message = "Vault must retain the generated login used by the rental."
  }
  assert {
    condition     = length(random_password.web.result) == 48 && can(regex("^[A-Za-z0-9]+$", random_password.web.result))
    error_message = "The login must be a generated 48-character alphanumeric credential."
  }
  assert {
    condition     = vault_kv_secret_v2.web.name == "alwaldend.com/vault1/approles/src_infra_comfyui/web"
    error_message = "The login must use the component AppRole secret namespace."
  }
  assert {
    condition = (
      vastai_instance.comfyui.label == "src_infra_comfyui" &&
      startswith(vastai_instance.comfyui.image, "docker.io/alwaldend/infra_comfyui:") &&
      vastai_instance.comfyui.runtype == "args" &&
      vastai_instance.comfyui.wait_for_ports == toset(["22/tcp", "7860/tcp"]) &&
      vastai_instance.comfyui.offer_id == 17 &&
      vastai_instance.comfyui.disk_gb == local.hardware.disk_gb &&
      vastai_instance.comfyui.docker_options == "-p 22:22 -p 7860:7860 -e IMAGEGEN_PROFILE=noobai" &&
      local.https_url == "https://203.0.113.2:27860" &&
      strcontains(output.ssh_forward_command, "127.0.0.1:18188 -p 31234") &&
      length(data.vault_kv_secret_v2.huggingface) == 0 &&
      vastai_instance.comfyui.onstart == "" &&
      tolist(vault_pki_secret_backend_cert.rental.ip_sans) == tolist(["203.0.113.2"]) &&
      vault_pki_secret_backend_cert.rental.auto_renew &&
      vault_pki_secret_backend_cert.rental.name == "src_infra_comfyui" &&
      vault_pki_secret_backend_cert.rental.ttl == "86400s"
    )
    error_message = "Issue a rental IP certificate and deliver the key and bcrypt login separately from the launch request."
  }
}

run "deliver_private_configuration" {
  command = plan
  assert {
    condition = (
      local.tls_bundle.token == "" &&
      local.tls_bundle.login == "${local.configuration.web_username}:${random_password.web.bcrypt_hash}" &&
      local.tls_bundle.private_key == vault_pki_secret_backend_cert.rental.private_key &&
      local.tls_bundle.certificate == vault_pki_secret_backend_cert.rental.certificate &&
      local.tls_bundle.issuing_ca == vault_pki_secret_backend_cert.rental.issuing_ca &&
      output.https_url == "https://203.0.113.2:27860"
    )
    error_message = "The delivery must use the issued certificate, issuer chain, private key and hashed login."
  }
}

run "gated_profile" {
  command = plan
  variables {
    model_profile    = "flux"
    hardware_profile = "96gb"
  }

  assert {
    condition = (
      vastai_instance.comfyui.disk_gb == 150 &&
      vastai_instance.comfyui.docker_options == "-p 22:22 -p 7860:7860 -e IMAGEGEN_PROFILE=flux" &&
      vastai_instance.comfyui.onstart == "" &&
      local.tls_bundle.token == "fixture-model-token" &&
      !strcontains(vastai_instance.comfyui.docker_options, "fixture-model-token")
    )
    error_message = "Only the gated profile should receive a model credential through verified SSH."
  }
}

run "reject_missing_model_token" {
  command = plan
  variables {
    model_profile = "flux"
  }
  override_data {
    target          = data.vault_kv_secret_v2.huggingface[0]
    override_during = plan
    values          = { data = { token = "" } }
  }
  expect_failures = [data.vault_kv_secret_v2.huggingface[0]]
}

run "unknown_profile" {
  command = plan
  variables {
    model_profile = "unknown"
  }
  expect_failures = [var.model_profile]
}
