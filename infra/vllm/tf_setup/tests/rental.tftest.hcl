mock_provider "vastai" {}

override_module {
  target = module.vllm
  outputs = {
    instance_id         = "123"
    ssh_forward_command = "ssh -N -L 127.0.0.1:8000:127.0.0.1:8000 example"
    local_url           = "http://127.0.0.1:8000"
  }
}

run "default_rental" {
  command = plan
  assert {
    condition     = length(local.prepare) == 0 && length(local.args) == 0 && local.command == "vllm serve Tongyi-MAI/Z-Image-Turbo --omni --host 127.0.0.1 --port 8000"
    error_message = "Serve the default Omni model on loopback without installing a plugin."
  }
  assert {
    condition     = local.hardware.min_gpu_ram_gb == 47 && local.hardware.disk_gb == 100 && local.hardware.max_hourly_price == 1
    error_message = "Preserve the default VRAM, disk and hourly ceiling."
  }
}

run "gguf_diffusion" {
  command = plan
  variables { model_profile = "qwen-image-gguf" }
  assert {
    condition = (
      startswith(local.command, "vllm serve Qwen/Qwen-Image --omni ") &&
      contains(local.prepare, "vllm-gguf-plugin==${local.configuration.gguf_plugin_version}") &&
      local.args[0] == "--diffusion-quantization-config" &&
      jsondecode(local.args[1]) == { method = "gguf", gguf_model = "QuantStack/Qwen-Image-GGUF/Qwen_Image-Q4_K_M.gguf" }
    )
    error_message = "Pair the selected base model with its GGUF transformer and pinned plugin."
  }
}

run "tool_choice" {
  command = plan
  variables { model_profile = "minicpm-o" }
  assert {
    condition = (
      length(local.prepare) == 0 && startswith(local.command, "vllm serve openbmb/MiniCPM-o-4_5 --omni ") &&
      join(" ", local.args) == "--deploy-config /app/vllm-omni/vllm_omni/deploy/minicpmo_4_5_turn.yaml --enable-auto-tool-choice --tool-call-parser hermes"
    )
    error_message = "Select the turn-based Omni server with automatic tool choice."
  }
}

run "hardware_only" {
  command = plan
  variables { hardware_profile = "96gb" }
  assert {
    condition     = local.hardware.min_gpu_ram_gb == 95 && local.hardware.disk_gb == 150 && local.hardware.max_hourly_price == 3 && startswith(local.command, "vllm serve Tongyi-MAI/Z-Image-Turbo ")
    error_message = "A hardware override must leave the default model in place."
  }
}

run "reject_unknown_model" {
  command = plan
  variables { model_profile = "example/model; id" }
  expect_failures = [var.model_profile]
}

run "reject_unknown_hardware" {
  command = plan
  variables { hardware_profile = "unknown" }
  expect_failures = [var.hardware_profile]
}

run "drama_3_speech" {
  command = plan
  variables { model_profile = "drama-3" }
  assert {
    condition     = local.command == "vllm serve fishaudio/drama-3 --omni --host 127.0.0.1 --port 8000" && length(local.prepare) == 0 && length(local.args) == 0
    error_message = "Serve Drama 3 through the SSH forward using the native speech pipeline without extra packages or flags."
  }
}
