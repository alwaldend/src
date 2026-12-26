run "private_cluster" {
  command = plan

  module {
    source = "../../../projects/tf_modules/dns_records/normalize"
  }

  variables {
    document = jsondecode(file("dnsconfig.json"))
  }

  assert {
    condition = (
      output.normalized_records["api/CNAME/dc1"].name == "api.harbor.alwaldend.com" &&
      output.normalized_records["api/CNAME/dc1"].value == output.normalized_records["controlplane1/A/dc1"].name &&
      output.normalized_records["controlplane1/A/dc1"].value != output.normalized_records["root/A/dc1"].value
    )
    error_message = "The Harbor API must resolve to the Talos node on a separate address from the registry."
  }

  assert {
    condition = (
      output.normalized_records["root/A/dc1"].name == "harbor.alwaldend.com" &&
      output.normalized_records["host1/A/dc1"].name == "host1.harbor.alwaldend.com" &&
      alltrue([for record in output.normalized_records : record.view == "dc1"])
    )
    error_message = "Keep the registry and legacy host records and publish Harbor records only in DC1."
  }
}
