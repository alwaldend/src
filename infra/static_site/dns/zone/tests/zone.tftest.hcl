mock_provider "yandex" {}

variables {
  folder_id = "fixture-folder"
}

run "delegate_cname_target" {
  command = plan
  assert {
    condition = (
      yandex_dns_zone.origin.zone == "yc.static-site.alwaldend.com." &&
      yandex_dns_zone.origin.name == "static-site-origin" && yandex_dns_zone.origin.public
    )
    error_message = "Expose the public origin zone used by the instance group."
  }
  assert {
    condition = (
      length(local.records) == 3 &&
      local.records.site.CNAME.name == "static-site.alwaldend.com." &&
      local.records.site.CNAME.target == yandex_dns_zone.origin.zone &&
      alltrue([for record in local.records : one(record.dsp) == "global"]) &&
      alltrue([for record in local.records : record.NS.name == yandex_dns_zone.origin.zone if can(record.NS)]) &&
      toset([for record in local.records : record.NS.address if can(record.NS)]) == toset(["ns1.yandexcloud.net.", "ns2.yandexcloud.net."])
    )
    error_message = "Delegate only the alias target and keep the public name free of NS records."
  }
}
