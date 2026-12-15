mock_provider "yandex" {}

variables {
  folder_id = "fixture-folder"
}

run "delegation_only" {
  command = plan
  assert {
    condition = (
      yandex_dns_zone.site.zone == "static-site.alwaldend.com." &&
      yandex_dns_zone.site.public &&
      length(local.records) == 2 &&
      toset([for record in local.records : record.NS.address]) == toset(["ns1.yandexcloud.net.", "ns2.yandexcloud.net."]) &&
      alltrue([for record in local.records : record.NS.name == yandex_dns_zone.site.zone && one(record.dsp) == "global"])
    )
    error_message = "Delegate only the public site zone to both Yandex nameservers."
  }
  assert {
    condition     = length(data.yandex_vpc_address.site) == 0 && length(yandex_dns_recordset.site) == 0
    error_message = "DNS must work before the hosting address exists."
  }
}

run "publish_existing_address" {
  command = plan
  variables { publish_address = true }
  override_data {
    target = data.yandex_vpc_address.site
    values = { external_ipv4_address = [{ address = "192.0.2.42" }] }
  }
  assert {
    condition = (
      one(data.yandex_vpc_address.site).name == "static-site" &&
      one(yandex_dns_recordset.site).name == yandex_dns_zone.site.zone &&
      one(yandex_dns_recordset.site).type == "A" &&
      one(one(yandex_dns_recordset.site).data) == "192.0.2.42"
    )
    error_message = "Only publish the existing site address at the zone apex."
  }
}
