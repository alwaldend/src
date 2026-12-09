terraform {
  required_version = ">= 1.11"
  required_providers {
    mlflow = {
      source = "alwaldend/mlflow"
    }
  }
}

variable "openai_api_key" {
  type      = string
  sensitive = true
  ephemeral = true
}

variable "openai_api_key_revision" {
  type    = number
  default = 1
}

provider "mlflow" {}

resource "mlflow_gateway_connection" "openai" {
  name             = "openai-gateway"
  llm_provider     = "openai"
  api_key_wo       = var.openai_api_key
  api_key_revision = var.openai_api_key_revision
}

resource "mlflow_gateway_model" "chat" {
  name          = "gateway-chat"
  llm_provider  = "openai"
  model_name    = "gpt-5-mini"
  connection_id = mlflow_gateway_connection.openai.id
}

resource "mlflow_gateway_endpoint" "chat" {
  name           = "chat"
  model_id       = mlflow_gateway_model.chat.id
  usage_tracking = true
}

output "chat_endpoint" {
  value = mlflow_gateway_endpoint.chat.name
}
