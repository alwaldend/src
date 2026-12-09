terraform {
  required_version = ">= 1.11"
  required_providers {
    mlflow = {
      source  = "alwaldend/mlflow"
      version = "0.0.0-dev"
    }
  }
}

variable "api_keys" {
  description = "LLM provider API keys keyed by gateway connection name."
  type        = map(string)
  ephemeral   = true
  sensitive   = true
}

variable "api_key_revisions" {
  description = "Vault KV versions of the corresponding API keys."
  type        = map(number)
}

locals {
  inventory = jsondecode(file("${path.module}/gateways.json"))
  hostname  = jsondecode(file("${path.module}/../dns/dnsconfig.json")).records.local.A.name
}

provider "mlflow" {
  tracking_uri = "https://${local.hostname}"
}

resource "mlflow_gateway_connection" "gateway" {
  for_each         = local.inventory.connections
  name             = each.key
  llm_provider     = each.value.llm_provider
  api_key_wo       = var.api_keys[each.key]
  api_key_revision = var.api_key_revisions[each.key]
}

resource "mlflow_gateway_model" "gateway" {
  for_each      = local.inventory.gateways
  name          = each.key
  llm_provider  = local.inventory.connections[each.value.connection].llm_provider
  model_name    = each.value.model_name
  connection_id = mlflow_gateway_connection.gateway[each.value.connection].id
}

resource "mlflow_gateway_endpoint" "gateway" {
  for_each = {
    for name, gateway in local.inventory.gateways : name => gateway if local.inventory.enable_endpoints
  }
  name           = each.key
  model_id       = mlflow_gateway_model.gateway[each.key].id
  usage_tracking = coalesce(try(each.value.usage_tracking, null), true)
}
