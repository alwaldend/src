variable "names" {
  type        = set(string)
  nullable    = false
  description = "Infrastructure AppRole names eligible for credential delivery."
  validation {
    condition     = alltrue([for name in var.names : can(regex("^src_infra_[a-z][a-z0-9_]*$", name)) && name != "src_infra_vastai"])
    error_message = "Rental members must be consumer infrastructure AppRoles."
  }
}

output "group_name" {
  value = "src_infra_vastai_alwaldend_rentals"
}

output "destinations" {
  value = { for name in var.names : trimprefix(name, "src_infra_") => "alwaldend.com/vault1/approles/${name}/vastai" }
}
