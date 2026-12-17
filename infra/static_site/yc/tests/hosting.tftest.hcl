mock_provider "yandex" {
  mock_resource "yandex_vpc_address" {
    defaults = {
      external_ipv4_address = { address = "192.0.2.42" }
    }
  }

  mock_data "yandex_compute_image" {
    defaults = {
      id        = "fixture-site-image"
      family    = "static-site"
      folder_id = "fixture-folder"
      status    = "ready"
    }
  }

  mock_data "yandex_dns_zone" {
    defaults = {
      id     = "fixture-zone"
      zone   = "yc.static-site.alwaldend.com."
      public = true
    }
  }
}

variables {
  folder_id = "fixture-folder"
  image_id  = "fixture-site-image"
}

run "missing_boot_image" {
  command = plan
  variables { image_id = null }
  expect_failures = [data.yandex_compute_image.site]
}

run "prepare_hosting_without_group" {
  command = apply
  variables { image_id = null }
  plan_options {
    target = [
      yandex_dns_recordset.origin,
      yandex_storage_bucket_grant.content,
      yandex_storage_bucket_grant.state,
      yandex_storage_bucket_grant.config,
    ]
  }
  assert {
    condition = (
      yandex_vpc_address.site.name == "static-site" &&
      one(yandex_vpc_address.site.external_ipv4_address).zone_id == "ru-central1-a" &&
      yandex_dns_recordset.origin.zone_id == "fixture-zone" &&
      yandex_dns_recordset.origin.name == "yc.static-site.alwaldend.com." &&
      yandex_dns_recordset.origin.type == "A" &&
      one(yandex_dns_recordset.origin.data) == "192.0.2.42"
    )
    error_message = "Publish the reserved IP at the public CNAME target independently of the group."
  }
}

run "foreign_image" {
  command = plan
  override_data {
    target = data.yandex_compute_image.site
    values = { folder_id = "another-folder", family = "static-site", status = "ready" }
  }
  expect_failures = [data.yandex_compute_image.site]
}

run "wrong_image_family" {
  command = plan
  override_data {
    target = data.yandex_compute_image.site
    values = { folder_id = "fixture-folder", family = "distribution", status = "ready" }
  }
  expect_failures = [data.yandex_compute_image.site]
}

run "image_import_in_progress" {
  command = plan
  override_data {
    target = data.yandex_compute_image.site
    values = { folder_id = "fixture-folder", family = "static-site", status = "creating" }
  }
  expect_failures = [data.yandex_compute_image.site]
}

run "private_origin" {
  command = plan
  override_data {
    target = data.yandex_dns_zone.origin
    values = { public = false }
  }
  expect_failures = [data.yandex_dns_zone.origin]
}

run "production_group" {
  command = plan

  assert {
    condition = (
      yandex_compute_instance_group.site.scale_policy[0].fixed_scale[0].size == 1 &&
      length(yandex_compute_instance_group.site.scale_policy[0].auto_scale) == 0 &&
      data.yandex_compute_image.site.image_id == var.image_id &&
      yandex_compute_instance_group.site.instance_template[0].boot_disk[0].initialize_params[0].image_id == var.image_id &&
      length(yandex_compute_instance_group.site.instance_template[0].secondary_disk) == 0 &&
      length(yandex_compute_instance_group.site.load_balancer) == 0 &&
      length(yandex_compute_instance_group.site.application_load_balancer) == 0
    )
    error_message = "Run a single guest with one boot disk and no load balancer."
  }

  assert {
    condition = (
      yandex_compute_instance_group.site.instance_template[0].network_interface[0].ip_address == cidrhost(one(yandex_vpc_subnet.site.v4_cidr_blocks), 12)
    )
    error_message = "Assign the private address configured on the boot disk."
  }

  assert {
    condition = anytrue([
      for check in yandex_compute_instance_group.site.health_check :
      try(one(check.tcp_options).port == 443, false) && check.unhealthy_threshold > 1
    ])
    error_message = "Recover an unresponsive guest even when Compute reports it as running."
  }

  assert {
    condition = (
      yandex_compute_instance_group.site.instance_template[0].metadata_options[0].aws_v2_http_endpoint == 2 &&
      yandex_compute_instance_group.site.instance_template[0].metadata_options[0].aws_v2_http_token == 2 &&
      yandex_compute_instance_group.site.instance_template[0].metadata_options[0].gce_http_endpoint == 1 &&
      yandex_compute_instance_group.site.instance_template[0].metadata_options[0].gce_http_token == 1 &&
      yandex_compute_instance_group.site.instance_template[0].metadata_options[0].aws_v1_http_endpoint == 2 &&
      yandex_compute_instance_group.site.instance_template[0].metadata_options[0].aws_v1_http_token == 2
    )
    error_message = "Only the GCE service account metadata endpoint should supply temporary IAM tokens."
  }
}

# The mock provider resolves generated IDs without contacting Yandex Cloud.
run "routing_and_access" {
  command = apply

  assert {
    condition = (
      yandex_compute_instance_group.site.service_account_id == yandex_iam_service_account.controller.id &&
      yandex_compute_instance_group.site.instance_template[0].service_account_id == yandex_iam_service_account.guest.id &&
      yandex_iam_service_account.guest.id != yandex_iam_service_account.controller.id
    )
    error_message = "Only the guest identity belongs in the VM template."
  }

  assert {
    condition = (
      output.buckets == {
        content = "com-alwaldend-static-site-content"
        state   = "com-alwaldend-static-site-state"
        config  = "com-alwaldend-static-site-config"
      } &&
      alltrue([for bucket in [yandex_storage_bucket.content, yandex_storage_bucket.state, yandex_storage_bucket.config] :
        !bucket.force_destroy && !one(bucket.anonymous_access_flags).read &&
        !one(bucket.anonymous_access_flags).list && !one(bucket.anonymous_access_flags).config_read
      ])
    )
    error_message = "Expose separate private content, state and config buckets."
  }

  assert {
    condition = (
      yandex_storage_bucket_grant.content.bucket == output.buckets.content &&
      one(yandex_storage_bucket_grant.content.grant).id == yandex_iam_service_account.guest.id &&
      one(yandex_storage_bucket_grant.content.grant).permissions == toset(["READ"]) &&
      length(yandex_storage_bucket.content.server_side_encryption_configuration) == 0
    )
    error_message = "Give the guest read-only access to site files without KMS."
  }

  assert {
    condition = (
      yandex_storage_bucket_grant.state.bucket == output.buckets.state &&
      one(yandex_storage_bucket_grant.state.grant).id == yandex_iam_service_account.guest.id &&
      one(yandex_storage_bucket_grant.state.grant).permissions == toset(["READ", "WRITE"]) &&
      try(yandex_storage_bucket.state.server_side_encryption_configuration[0].rule[0].apply_server_side_encryption_by_default[0], null) == {
        sse_algorithm     = "aws:kms"
        kms_master_key_id = yandex_kms_symmetric_key.acme.id
      }
    )
    error_message = "Give the guest read and write access to encrypted ACME state."
  }

  assert {
    condition = (
      yandex_storage_bucket_grant.config.bucket == output.buckets.config &&
      one(yandex_storage_bucket_grant.config.grant).id == yandex_iam_service_account.guest.id &&
      one(yandex_storage_bucket_grant.config.grant).permissions == toset(["READ"]) &&
      one(yandex_storage_bucket.config.versioning).enabled &&
      try(yandex_storage_bucket.config.server_side_encryption_configuration[0].rule[0].apply_server_side_encryption_by_default[0], null) == {
        sse_algorithm     = "aws:kms"
        kms_master_key_id = yandex_kms_symmetric_key.config.id
      }
    )
    error_message = "Keep configuration versioned, encrypted and read-only for the guest."
  }

  assert {
    condition = (
      yandex_kms_symmetric_key.config.id != yandex_kms_symmetric_key.acme.id &&
      yandex_kms_symmetric_key.config.folder_id == var.folder_id &&
      yandex_kms_symmetric_key_iam_member.config_reader.symmetric_key_id == yandex_kms_symmetric_key.config.id &&
      yandex_kms_symmetric_key_iam_member.config_reader.role == "kms.keys.decrypter" &&
      yandex_kms_symmetric_key_iam_member.config_reader.member == "serviceAccount:${yandex_iam_service_account.guest.id}"
    )
    error_message = "Grant the guest decryption only on the separate config key."
  }

  assert {
    condition = (
      yandex_kms_symmetric_key.acme.folder_id == var.folder_id &&
      yandex_kms_symmetric_key_iam_member.guest.symmetric_key_id == yandex_kms_symmetric_key.acme.id &&
      yandex_kms_symmetric_key_iam_member.guest.role == "kms.keys.encrypterDecrypter" &&
      yandex_kms_symmetric_key_iam_member.guest.member == "serviceAccount:${yandex_iam_service_account.guest.id}"
    )
    error_message = "Grant the guest encryption and decryption on the dedicated ACME key."
  }

  assert {
    condition = (
      data.yandex_dns_zone.origin.name == "static-site-origin" &&
      data.yandex_dns_zone.origin.folder_id == var.folder_id &&
      toset([for grant in yandex_resourcemanager_folder_iam_member.controller : grant.role]) == toset(["compute.editor", "vpc.user", "vpc.publicAdmin"])
    )
    error_message = "Use the site folder's origin and limit the controller to compute and networking."
  }

  assert {
    condition = (
      one(yandex_compute_instance_group.site.instance_template[0].network_interface).security_group_ids == toset([yandex_vpc_security_group.site.id]) &&
      one(yandex_compute_instance_group.site.instance_template[0].network_interface).subnet_ids == toset([yandex_vpc_subnet.site.id]) &&
      alltrue([for rule in yandex_vpc_security_group.site.ingress : rule.protocol == "TCP"]) &&
      toset([for rule in yandex_vpc_security_group.site.ingress : rule.port]) == toset([80, 443])
    )
    error_message = "Only HTTP and HTTPS may reach the VM."
  }

  assert {
    condition = (
      yandex_compute_instance_group.site.deploy_policy[0].max_expansion == 0 &&
      one(yandex_vpc_address.site.external_ipv4_address).zone_id == yandex_vpc_subnet.site.zone &&
      alltrue([for nic in yandex_compute_instance_group.site.instance_template[0].network_interface :
        nic.nat && nic.nat_ip_address == one(yandex_dns_recordset.origin.data) && length(nic.nat_dns_record) == 0
      ])
    )
    error_message = "Use the reserved origin IP directly on one VM without automatic DNS registration."
  }
}
