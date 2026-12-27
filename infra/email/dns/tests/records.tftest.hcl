mock_provider "cloudflare" {}
mock_provider "routeros" { alias = "dns" }

variables {
  dns_cloudflare_zone_id = "0123456789abcdef0123456789abcdef"
}

run "mail_ownership" {
  command = plan

  assert {
    condition = var.dns_enabled && !anytrue([
      for key in keys(output.dns_import_addresses) : startswith(key, "globalsign_verification/")
    ]) && alltrue([
      for key in ["protonmail_mx_primary/MX", "simplelogin_spf/TXT", "yandex_dkim/TXT"] :
      try(
        output.dns_import_addresses["${key}/global"] == "module.global.cloudflare_dns_record.records[\"${key}/global\"]" &&
        output.dns_import_addresses["${key}/dc1"] == "module.dc1[0].routeros_ip_dns_record.records[\"${key}/dc1\"]",
        false
      )
    ])
    error_message = "Email must retain all three mail services in both views and leave GlobalSign in DNS."
  }
}
