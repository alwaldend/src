variable "model" {
  type    = string
  default = null
  validation {
    condition     = var.model == null ? true : contains(keys(local.profile_identifiers), var.model) || can(regex("^[A-Za-z0-9][A-Za-z0-9_.-]*/[A-Za-z0-9][A-Za-z0-9_.-]*(:[A-Za-z0-9_][A-Za-z0-9_.-]*)?$", var.model))
    error_message = "Use a profile name or a public Hugging Face model identifier."
  }
  description = "Model profile name or public Hugging Face GGUF identifier with optional quantization. Null uses the configured default profile."
}

variable "context_size" {
  type        = number
  default     = 262144
  nullable    = false
  description = "Context tokens for one llama.cpp session."
  validation {
    condition     = var.context_size >= 1 && floor(var.context_size) == var.context_size
    error_message = "Context size must be a positive whole number of tokens."
  }
}

locals {
  base_profiles = local.configuration.model_profiles
  profiles = merge(local.base_profiles, {
    for name, variant in local.configuration.model_variants :
    name => merge(local.base_profiles[variant.profile], variant)
  })
  profile_identifiers = {
    for name, profile in local.profiles :
    name => join(":", compact([profile.repository, try(profile.quantization, null)]))
  }

  # Only an explicit profile name selects a variant. Direct identifiers keep the base settings.
  selection        = coalesce(var.model, local.configuration.model_profile)
  model_identifier = lookup(local.profile_identifiers, local.selection, local.selection)
  repository       = split(":", local.model_identifier)[0]
  by_repository    = { for profile in local.base_profiles : profile.repository => profile }
  profile          = try(local.profiles[local.selection], local.by_repository[local.repository], {})
  slots            = try(local.profile.slots, 2)
  disk_gb          = try(local.profile.disk_gb, 100)
  max_hourly_price = try(local.profile.max_hourly_price, null)
  assets           = concat(try([local.profile.projector], []), try([local.profile.lora], []))

  arguments = concat(
    ["--device", "CUDA0", "-hf", local.model_identifier, "--host", "127.0.0.1", "--port", tostring(local.port)],
    ["--jinja", "--load-mode", "mmap", "--lazy-mode", "auto", "-ngl", "all"],
    try(local.profile.args, []),
    try(["--mmproj", local.profile.projector.path], ["--no-mmproj"]),
    try(["--lora", local.profile.lora.path], []),
    ["-c", tostring(var.context_size * local.slots), "-np", tostring(local.slots)],
  )
}
