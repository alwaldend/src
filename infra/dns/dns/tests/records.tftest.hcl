mock_provider "cloudflare" {}
mock_provider "routeros" { alias = "dns" }

variables {
  dns_cloudflare_zone_id = "0123456789abcdef0123456789abcdef"
}

run "domain_verification" {
  command = plan

  assert {
    condition = var.dns_enabled && (
      try(output.dns_import_addresses["globalsign_verification/TXT/global"], "") == "module.global.cloudflare_dns_record.records[\"globalsign_verification/TXT/global\"]" &&
      try(output.dns_import_addresses["globalsign_verification/TXT/dc1"], "") == "module.dc1[0].routeros_ip_dns_record.records[\"globalsign_verification/TXT/dc1\"]" &&
      !anytrue([for key in keys(output.dns_import_addresses) : can(regex("^(protonmail|simplelogin|yandex)_", key))])
    )
    error_message = "DNS must retain both GlobalSign addresses and exclude the transferred mail records."
  }
}
