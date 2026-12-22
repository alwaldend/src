terraform {
  required_providers {
    docker = {
      source  = "docker/docker"
      version = "0.8.0"
    }
  }
}

locals {
  repositories = jsondecode(file("${path.module}/../config.json")).repositories
}

resource "docker_hub_repository" "repositories" {
  for_each = local.repositories

  namespace        = "alwaldend"
  name             = each.key
  private          = lookup(each.value, "private", false)
  description      = lookup(each.value, "description", null)
  full_description = lookup(each.value, "full_description", null)

  lifecycle {
    prevent_destroy = true

    precondition {
      condition     = can(regex("^[a-z0-9_-]+$", each.key))
      error_message = "Use lowercase letters, digits, hyphens and underscores in Docker Hub repository names."
    }

    precondition {
      condition     = length(setsubtract(keys(each.value), ["private", "description", "full_description"])) == 0
      error_message = "Unsupported setting for ${each.key}. Only private, description and full_description are allowed."
    }
  }
}
