terraform {
  required_providers {
    gitlab = {
      source  = "gitlabhq/gitlab"
      version = "19.2.1"
    }
    tls = {
      source  = "hashicorp/tls"
      version = "4.4.2"
    }
    vault = {
      source  = "hashicorp/vault"
      version = "5.8.0"
    }
  }
}

locals {
  gitlab_api_url = "https://mlops-rc.gitlab.yandexcloud.net/api/v4/"
}

provider "gitlab" {
  base_url = local.gitlab_api_url
}

provider "vault" {
  skip_child_token = true
}
