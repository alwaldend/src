resource "yandex_iam_service_account" "controller" {
  name = "${local.name}-controller"
}

resource "yandex_resourcemanager_folder_iam_member" "controller" {
  for_each  = toset(["compute.editor", "vpc.user", "vpc.publicAdmin"])
  folder_id = var.folder_id
  role      = each.key
  member    = "serviceAccount:${yandex_iam_service_account.controller.id}"
}

resource "yandex_iam_service_account_iam_member" "attach_guest" {
  service_account_id = yandex_iam_service_account.guest.id
  role               = "iam.serviceAccounts.user"
  member             = "serviceAccount:${yandex_iam_service_account.controller.id}"
}

data "yandex_compute_image" "site" {
  image_id = var.image_id

  lifecycle {
    precondition {
      condition     = try(trimspace(var.image_id) != "", false)
      error_message = "Select a published boot image before planning the group."
    }

    postcondition {
      condition     = self.folder_id == var.folder_id && self.family == local.name && self.status == "ready"
      error_message = "Select a ready image from the static-site family in the site folder."
    }
  }
}

resource "yandex_compute_instance_group" "site" {
  name               = local.name
  folder_id          = var.folder_id
  service_account_id = yandex_iam_service_account.controller.id

  depends_on = [
    yandex_resourcemanager_folder_iam_member.controller,
    yandex_iam_service_account_iam_member.attach_guest,
    yandex_storage_bucket_grant.content,
    yandex_storage_bucket_grant.state,
    yandex_storage_bucket_grant.config,
  ]

  scale_policy {
    fixed_scale {
      size = 1
    }
  }

  allocation_policy {
    zones = [local.zone]
  }

  deploy_policy {
    max_unavailable = 1
    max_expansion   = 0
    max_creating    = 1
    max_deleting    = 1
  }

  health_check {
    interval            = 10
    timeout             = 5
    healthy_threshold   = 2
    unhealthy_threshold = 3

    tcp_options { port = 443 }
  }

  instance_template {
    platform_id        = "standard-v2"
    service_account_id = yandex_iam_service_account.guest.id

    resources {
      cores         = 2
      core_fraction = 20
      memory        = 2
    }

    boot_disk {
      initialize_params {
        image_id = data.yandex_compute_image.site.id
        type     = "network-hdd"
      }
    }

    network_interface {
      network_id         = yandex_vpc_network.site.id
      subnet_ids         = [yandex_vpc_subnet.site.id]
      ip_address         = one(jsondecode(file("${path.module}/../ops.json")).RunConfig.Nics).IPAddress
      security_group_ids = [yandex_vpc_security_group.site.id]
      nat                = true
      nat_ip_address     = one(yandex_vpc_address.site.external_ipv4_address).address
    }

    # The provider uses 1 for enabled and 2 for disabled.
    metadata_options {
      aws_v2_http_endpoint = 2
      aws_v2_http_token    = 2
      aws_v1_http_endpoint = 2
      aws_v1_http_token    = 2
      gce_http_endpoint    = 1
      gce_http_token       = 1
    }
  }
}
