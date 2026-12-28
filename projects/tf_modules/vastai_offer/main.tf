terraform {
  required_providers {
    vastai = {
      source = "alwaldend/vastai"
    }
  }
}

variable "offer_id" {
  type        = number
  default     = null
  description = "Optional reviewed on-demand offer ID. Automatic selection follows rental_mode."

  validation {
    condition     = var.offer_id == null ? true : var.offer_id > 0 && floor(var.offer_id) == var.offer_id
    error_message = "offer_id must be a positive integer."
  }
}

variable "min_gpu_ram_gb" {
  type        = number
  default     = 32
  description = "Minimum VRAM per GPU for automatic offer selection, in GiB."
  nullable    = false

  validation {
    condition     = var.min_gpu_ram_gb >= 32
    error_message = "min_gpu_ram_gb must be at least 32."
  }
}

variable "max_hourly_price" {
  type        = number
  default     = 1
  description = "Maximum API-reported hourly USD price for automatic selection, including the requested disk allocation. This is not a total spending limit."
  nullable    = false

  validation {
    condition     = var.max_hourly_price > 0
    error_message = "max_hourly_price must be positive."
  }
}

variable "gpu_name" {
  type        = string
  default     = null
  description = "Optional exact GPU model filter for automatic selection, for example RTX 4090."
}

variable "rental_mode" {
  type        = string
  default     = "long-running"
  nullable    = false
  description = "Prioritize download price for short sessions or hourly price for long-running sessions."

  validation {
    condition     = contains(keys(local.offer_defaults.orders), var.rental_mode)
    error_message = "rental_mode must be short or long-running."
  }
}

variable "disk_gb" {
  type        = number
  description = "Requested disk allocation in GB, included in the hourly price filter."
  nullable    = false

  validation {
    condition     = var.disk_gb > 0
    error_message = "disk_gb must be positive."
  }
}

variable "direct_port_count" {
  type        = number
  description = "Minimum number of directly mapped ports, including SSH."
  nullable    = false

  validation {
    condition     = var.direct_port_count >= 1 && floor(var.direct_port_count) == var.direct_port_count
    error_message = "Request a positive whole number of direct ports."
  }
}

variable "allow_empty" {
  type        = bool
  default     = false
  nullable    = false
  description = "Return a null ID when no capacity is available so existing contracts can be maintained."
}

locals {
  offer_defaults = jsondecode(file("${path.module}/offer_defaults.json"))
  query = jsonencode(merge(local.offer_defaults.filters, {
    order             = local.offer_defaults.orders[var.rental_mode]
    gpu_ram           = { gte = var.min_gpu_ram_gb * 1024 }
    direct_port_count = { gte = var.direct_port_count }
    disk_space        = { gte = var.disk_gb }
    allocated_storage = var.disk_gb
    dph_total         = { lte = var.max_hourly_price }
  }, var.gpu_name == null ? {} : { gpu_name = { eq = var.gpu_name } }, var.offer_id == null ? {} : { ask_contract_id = { eq = var.offer_id } }))
}

data "vastai_offers" "gpu" {
  query = local.query

  lifecycle {
    postcondition {
      condition     = var.allow_empty || length(self.offers) > 0
      error_message = "No verified datacenter GPU offer matches the requested memory, storage, connectivity, and hourly price limit."
    }
    postcondition {
      condition = alltrue([for offer in self.offers :
        offer.hourly_price > 0 && offer.hourly_price <= var.max_hourly_price &&
        offer.gpu_ram_mb >= var.min_gpu_ram_gb * 1024 && offer.num_gpus == 1 &&
        (var.gpu_name == null || offer.gpu_name == var.gpu_name)
      ])
      error_message = "The returned offer exceeds the hourly price limit or does not meet GPU requirements."
    }
    postcondition {
      condition     = alltrue([for offer in self.offers : offer.hosting_type == 1 && offer.verification == "verified"])
      error_message = "The returned offer must confirm certified datacenter hosting_type=1 and verified status; missing tier metadata is rejected."
    }
    postcondition {
      condition     = var.offer_id == null ? true : alltrue([for offer in self.offers : offer.id == var.offer_id])
      error_message = "The returned offer does not match the requested offer ID."
    }
  }
}

output "id" {
  description = "First eligible offer in marketplace order, or null when empty results are allowed."
  value       = try(data.vastai_offers.gpu.offers[0].id, null)
}
